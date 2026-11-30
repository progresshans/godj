"""Install the generated SDK in an unrelated Go application using a local module proxy."""
import argparse
import base64
import hashlib
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo


ROOT = Path(__file__).resolve().parents[2]
FIXTURE = ROOT / "api/openapi/consumertest/testdata/client"
SDK = "example.com/godj-openapi-client"
VERSION = "v0.0.0"
APP = "example.com/godj-sdk-consumer"


def require(condition, message):
    if not condition:
        raise ValueError(message)


def sdk_files(source):
    documents = sorted((source / "specs").glob("*.json"))
    paths = [source / name for name in ("go.mod", "go.sum", "LICENSE.ogen", "NOTICE.md", "ogen.yml", "ogen-articlev2.yml")]
    paths.extend(documents)
    for document in documents:
        package = source / document.stem
        files = sorted(item for item in package.rglob("*") if not item.is_dir())
        require(any(item.suffix == ".go" for item in files), f"missing generated library {package.name}")
        paths.extend(files)
    require(documents and all(p.is_file() and not p.is_symlink() for p in paths), "missing or indirect SDK package input")
    return {p.relative_to(source).as_posix(): p.read_bytes() for p in paths}


def go_hash(files):
    # Go's h1 hashes sorted filenames and the SHA-256 of each file's bytes.
    lines = (hashlib.sha256(files[name]).hexdigest() + "  " + name + "\n" for name in sorted(files))
    return "h1:" + base64.b64encode(hashlib.sha256("".join(lines).encode()).digest()).decode()


def package(source, output):
    files = sdk_files(source)
    prefix = f"{SDK}@{VERSION}/"
    with ZipFile(output, "x") as archive:
        for name in sorted(files):
            entry = ZipInfo(prefix + name, (1980, 1, 1, 0, 0, 0))
            entry.create_system = 3
            entry.external_attr = 0o100644 << 16
            archive.writestr(entry, files[name], compress_type=ZIP_DEFLATED, compresslevel=6)


def revision():
    return subprocess.check_output(["git", "rev-parse", "HEAD", "HEAD^{tree}"], cwd=ROOT, text=True).splitlines()


def build(source, binary, output):
    output.mkdir()
    archive = output / "sdk.zip"
    package(source, archive)
    mirror = Path(subprocess.check_output(["go", "env", "GOMODCACHE"], text=True).strip()).resolve() / "cache/download"
    with tempfile.TemporaryDirectory(prefix="sdk-install-", dir=binary.parent) as scratch:
        root = Path(scratch)
        proxy = root / "proxy"
        versions = proxy / SDK / "@v"
        versions.mkdir(parents=True)
        shutil.copyfile(archive, versions / (VERSION + ".zip"))
        shutil.copyfile(source / "go.mod", versions / (VERSION + ".mod"))
        (versions / (VERSION + ".info")).write_text(json.dumps({"Version": VERSION, "Time": "2000-01-01T00:00:00Z"}))
        modules = root / "modules"
        app = root / "app"
        shutil.copytree(source / "cmd/consumer", app / "cmd/consumer")
        language = next(line for line in (source / "go.mod").read_text().splitlines() if line.startswith("go "))
        (app / "go.mod").write_text(f"module {APP}\n\n{language}\n\nrequire {SDK} {VERSION}\n")
        shutil.copyfile(source / "go.sum", app / "go.sum")
        env = os.environ | {"GOMODCACHE": str(modules), "GOPROXY": f"{proxy.as_uri()},{mirror.as_uri()},off",
                            "GOWORK": "off", "GOTOOLCHAIN": "local", "GONOPROXY": "none", "GOSUMDB": "off",
                            "GOFLAGS": os.environ.get("GOFLAGS", "") + " -modcacherw"}

        def go(*args):
            return subprocess.check_output(["go", *args], cwd=app, env=env)

        acquired = json.loads(go("mod", "download", "-json", SDK + "@" + VERSION))
        require((acquired["Path"], acquired["Version"]) == (SDK, VERSION) and
                Path(acquired["Zip"]).is_relative_to(modules) and Path(acquired["Zip"]).read_bytes() == archive.read_bytes(),
                "Go did not acquire the packaged SDK in the new module cache")
        go("list", "-mod=mod", "-deps", "./cmd/consumer")
        selected = json.loads(go("list", "-m", "-json", SDK))
        require("Replace" not in selected and selected["Version"] == VERSION and
                Path(selected["Dir"]) == modules / (SDK + "@" + VERSION), "Go selected another SDK installation")
        go("build", "-mod=readonly", "-trimpath", "-o", str(binary), "./cmd/consumer")
        (output / "build-info.json").write_bytes(go("version", "-m", "-json", str(binary)))
        shutil.copyfile(app / "go.mod", output / "consumer.mod")
        shutil.copyfile(app / "go.sum", output / "consumer.sum")
        checkout, tree = revision()
        receipt = {"checkout": checkout, "tree": tree, "module": SDK, "version": VERSION,
                   "sum": acquired["Sum"], "go_mod_sum": acquired["GoModSum"],
                   "binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest()}
        (output / "install.json").write_text(json.dumps(receipt, indent=2) + "\n")


def check_consumer_manifest(raw):
    with tempfile.TemporaryDirectory(prefix="go-sdk-manifest-") as scratch:
        directory = Path(scratch)
        path = directory / "go.mod"
        path.write_bytes(raw)
        env = os.environ | {"GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "",
                            "GOCACHE": str(directory / "build"), "GOMODCACHE": str(directory / "modules"), "GOPROXY": "off"}
        manifest = json.loads(subprocess.check_output(["go", "mod", "edit", "-json", str(path)], cwd=directory, env=env))
    require(manifest["Module"]["Path"] == APP and not manifest.get("Replace") and
            [(dep["Version"], dep.get("Indirect", False)) for dep in manifest["Require"] if dep["Path"] == SDK] ==
            [(VERSION, False)], "external application must require the versioned SDK")


def verify(read, files, expected_checks, checkout, tree):
    """Check the archived bytes against the generating source and the executable's native Go build information."""
    receipt = json.loads(read("go-sdk/install.json"))
    require((receipt["checkout"], receipt["tree"], receipt["module"], receipt["version"]) ==
            (checkout, tree, SDK, VERSION), "SDK installation source or version differs")
    prefix = f"{SDK}@{VERSION}/"
    wanted = {prefix + name: value for name, value in files.items()}
    with ZipFile(io.BytesIO(read("go-sdk/sdk.zip"))) as archive:
        require(sorted(archive.namelist()) == sorted(wanted), "SDK distribution file inventory differs")
        for name, value in wanted.items():
            require(archive.read(name) == value, "SDK distribution content differs: " + name)
    sums = {f"{SDK} {VERSION} {go_hash(wanted)}", f"{SDK} {VERSION}/go.mod {go_hash({'go.mod': files['go.mod']})}"}
    installed = set(read("go-sdk/consumer.sum").decode().splitlines())
    require(sums == {f"{SDK} {VERSION} {receipt['sum']}", f"{SDK} {VERSION}/go.mod {receipt['go_mod_sum']}"} and
            sums <= installed <= sums | set(files["go.sum"].decode().splitlines()), "external application has unpinned dependencies")
    check_consumer_manifest(read("go-sdk/consumer.mod"))
    linked = json.loads(read("go-sdk/build-info.json"))
    deps = linked["Deps"]
    require(linked["Path"] == APP + "/cmd/consumer" and linked["Main"]["Path"] == APP and not linked["Main"].get("Replace")
            and all(not dep.get("Replace") and f"{dep['Path']} {dep['Version']} {dep['Sum']}" in installed for dep in deps)
            and [dep["Sum"] for dep in deps if dep["Path"] == SDK and dep["Version"] == VERSION] == [receipt["sum"]],
            "independent consumer binary did not link the installed SDK and locked dependencies")
    http = read("openapi-client.json")
    execution = json.loads(read("go-sdk/execution.json"))
    require(execution == {"binary_sha256": receipt["binary_sha256"], "http_sha256": hashlib.sha256(http).hexdigest()} and
            len(bytes.fromhex(receipt["binary_sha256"])) == 32, "SDK binary or HTTP completion receipt differs")
    completed = json.loads(http)
    race = any(item["Key"] == "-race" and item["Value"] == "true" for item in linked["Settings"])
    checks = completed["checks"]
    require(set(completed) == {"checks", "race"} and completed["race"] is race and expected_checks and
            len(expected_checks) == len(set(expected_checks)) and sorted(checks) == sorted(expected_checks),
            "installed client did not complete the full HTTP and wire inventory in its compile mode")
    return {"sdk_module": SDK + "@" + VERSION, "sdk_sum": receipt["sum"], "sdk_http_checks": len(checks)}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    modes = parser.add_subparsers(dest="mode", required=True)
    installer = modes.add_parser("build")
    for name in ("source", "binary", "output"):
        installer.add_argument(name, type=Path)
    modes.add_parser("verify").add_argument("evidence", type=Path)
    args = parser.parse_args()
    if args.mode == "build":
        build(args.source.resolve(), args.binary.resolve(), args.output.resolve())
    else:
        checks = (FIXTURE.parent / "client-checks.txt").read_text().splitlines()
        print(json.dumps(verify(lambda name: (args.evidence / name).read_bytes(), sdk_files(FIXTURE), checks, *revision())))
