"""Exercise the published Article explorer in the locked Chromium and check its raw receipts."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import subprocess
import sys
import tempfile

from go_test_events import inspect
from helpdesk_browser import result_document

ROOT = Path(__file__).resolve().parents[2]
PROBE = ROOT / "examples/article/testdata/browser/explorer_probe.js"
SCHEMA = ROOT / "api/openapi/consumertest/testdata/client/specs/articlesession.json"
PACKAGE = "github.com/progresshans/godj/examples/article/internal/siteapp"
TEST = "TestArticleExplorerInChromium"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def read(path):
    return json.loads(path.read_bytes())


def git(revision):
    return subprocess.check_output(["git", "rev-parse", revision], cwd=ROOT, text=True).strip()


def require(condition, message):
    if not condition:
        raise ValueError(message)


def execute(tools, output, fixture):
    require(re.fullmatch(r"http://127\.0\.0\.1:[1-9][0-9]{0,4}", fixture["origin"]), "expected the local Article fixture")
    require(set(fixture) == {"origin", "editor", "reader"}, "unexpected fixture configuration")
    output.mkdir(exist_ok=True, parents=True)
    require(not (output / "browser.json").exists(), "browser evidence already exists")
    modules = tools.resolve(strict=True) / "node_modules"
    cli = modules / "@playwright/cli/playwright-cli.js"
    core = modules / "playwright-core"
    cli_version = read(cli.parent / "package.json")["version"]
    core_version = read(core / "package.json")["version"]
    require(cli_version == "0.1.22" and core_version == "1.64.0-alpha-1790635538000", "different Playwright toolchain")
    expected = next(item["browserVersion"] for item in read(core / "browsers.json")["browsers"] if item["name"] == "chromium")
    chromium = subprocess.check_output(["node", "-e", "process.stdout.write(require(process.argv[1]).chromium.executablePath())",
                                        str(modules / "playwright")], text=True).strip()
    require(Path(chromium).is_file(), "pinned Chromium is not installed")
    name = "godj-article-" + secrets.token_hex(5)
    with tempfile.TemporaryDirectory(prefix="article-explorer-") as temporary:
        scratch = Path(temporary)
        config = scratch / "cli.json"
        config.write_text(json.dumps({"browser": {"browserName": "chromium", "isolated": True,
            "launchOptions": {"executablePath": chromium, "headless": True}, "contextOptions": {"viewport": {"width": 1440, "height": 1000}}},
            "outputDir": str(scratch), "outputMode": "stdout", "timeouts": {"action": 10000, "navigation": 20000}}))
        probe = scratch / "run.js"
        probe.write_text("async (page) => (" + PROBE.read_text() + ")(page, " + json.dumps(fixture) + ")")

        def browser(*args):
            completed = subprocess.run(["node", str(cli), "-s=" + name, *map(str, args)], cwd=scratch,
                                       env=os.environ | {"CI": "1", "NO_UPDATE_NOTIFIER": "1"},
                                       capture_output=True, text=True, timeout=100)
            text = completed.stdout
            if completed.returncode or re.search(r"^### Error\b", text, re.MULTILINE):
                # The CLI can echo the run-code source. Only publish the error
                # section, with the two disposable passwords removed.
                detail = text.partition("### Error")[2].split("### ")[0][:800] or completed.stderr[:400]
                for key in ("editor", "reader"):
                    detail = detail.replace(fixture[key], "(redacted)")
                raise ValueError("Chromium " + str(args[0]) + " failed: " + detail)
            return text

        try:
            browser("open", fixture["origin"] + "/admin/login/", "--config=" + str(config))
            browser("snapshot")
            result = result_document(browser("run-code", "--filename", probe))
            require(result["browser_version"] == expected, "actual Chromium version differs")
            browser("snapshot")
            browser("screenshot", "--filename=" + str(output / "desktop.png"))
            browser("resize", "390", "844")
            layout_probe = scratch / "layout.js"
            layout_probe.write_text("""async (page) => {
                const fluid = await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth);
                const send = await page.getByRole("button", {name:"Send request"}).isVisible();
                return {fluid, send};
            }""")
            require(result_document(browser("run-code", "--filename", layout_probe)) == {"fluid": True, "send": True},
                    "the narrow viewport lost the request form or overflows horizontally")
            browser("screenshot", "--filename=" + str(output / "mobile.png"))
        finally:
            browser("close")
    (output / "openapi.json").write_bytes(result.pop("document").encode("utf-8"))
    for screenshot in ("desktop.png", "mobile.png"):
        require((output / screenshot).read_bytes().startswith(b"\x89PNG\r\n\x1a\n"), "missing screenshot")
    receipt = {"source_checkout": git("HEAD"), "source_tree": git("HEAD^{tree}"), "cli_version": cli_version, "core_version": core_version,
               "probe_sha256": digest(PROBE), "browser_closed": True, "mobile_form": True,
               "files": {p: digest(output / p) for p in ("openapi.json", "desktop.png", "mobile.png")}, **result}
    (output / "browser.json").write_text(json.dumps(receipt, indent=2) + "\n")


def verify(output):
    row, receipt = read(output / "native.json"), read(output / "browser.json")
    require((receipt["source_checkout"], receipt["source_tree"]) == (git("HEAD"), git("HEAD^{tree}")), "browser executed a different tree")
    require(receipt["probe_sha256"] == digest(PROBE) and receipt["browser_closed"] is True and receipt["mobile_form"] is True,
            "browser run is incomplete")
    require(set(receipt["files"]) == {"openapi.json", "desktop.png", "mobile.png"} and
            all(digest(output / p) == wanted for p, wanted in receipt["files"].items()), "browser files differ")
    require((output / "openapi.json").read_bytes() == SCHEMA.read_bytes(), "served schema differs from the SDK input")
    reference = read(ROOT / "api/openapi/browse/testdata/session-forms-drf318.json")
    require(receipt["guest"] == [reference["anonymous_status"]] * 2 and receipt["roles"] == reference["roles"] and
            receipt["missing_csrf"] == {"status": 403, "code": "csrf_rejected"}, "browser and DRF form or admission outcomes differ")
    edited, removed, paging = receipt["edited"], receipt["removed_id"], receipt["paging_id"]
    ids = [edited["id"], removed, paging]
    require(all(type(value) is int and value > 0 for value in ids) and len(set(ids)) == 3 and
            edited["title"] == "Article from API explorer" and edited["published"] is True and edited["summary"] is None and
            row == {k: edited[k] for k in ("id", "title", "published", "summary")} | {"total": 1}, "wrong persisted Article")
    articles = "/api/articles/"
    detail, discarded = articles + str(edited["id"]) + "/", articles + str(removed) + "/"
    expected = [("reader", "GET", articles, 200), ("reader", "POST", articles, 403), ("editor", "POST", articles, 400),
                ("editor", "POST", articles, 201), ("editor", "GET", detail, 200), ("editor", "PATCH", detail, 200),
                ("editor", "POST", articles, 201), ("editor", "POST", articles + "bulk/", 201), ("editor", "GET", articles, 200),
                ("editor", "DELETE", articles + str(paging) + "/", 204), ("editor", "DELETE", discarded, 204), ("editor", "GET", discarded, 404),
                ("editor", "GET", articles, 200)]
    actual = receipt["observations"]
    require([(r["role"], r["method"], r["path"], r["status"]) for r in actual] == expected and
            [r["via"] for r in actual] == ["explorer", "api"] + ["explorer"] * (len(expected) - 2) and
            actual[1]["code"] == "permission_denied" and actual[3]["location"] == detail and
            actual[6]["location"] == discarded and actual[-2]["code"] == "not_found", "missing explorer request or incorrect resource")
    require(receipt["followed"] == [{"label": label, "path": path, "status": 200} for label, path in
                                     (("Open created resource", detail), ("Next page", articles + "?page=2"), ("Previous page", articles))],
            "created-resource or pagination links did not return to the documented GET operation")
    require(receipt["operations"] == sum("operationId" in op for methods in read(SCHEMA)["paths"].values() for op in methods.values()),
            "the browser did not expose the published operations")
    events = inspect(output / "events.jsonl")
    failures = events.verify(required=[(PACKAGE, TEST)], packages=[PACKAGE], no_skips=True)
    require(not failures, str(failures))
    print("Verified the Article explorer in Chromium, its served document, both account roles and the reopened SQLite row.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="action", required=True)
    run = commands.add_parser("run")
    run.add_argument("--tools", required=True, type=Path)
    run.add_argument("--output", required=True, type=Path)
    commands.add_parser("verify").add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    if args.action == "run":
        execute(args.tools, args.output.resolve(), json.load(sys.stdin))
    else:
        verify(args.output)
