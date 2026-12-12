"""Exercise the published Article explorer in the locked Chromium and check its raw receipts."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import subprocess
import sys
import tempfile

from go_test_events import inspect
from helpdesk_browser import result_document
from browser_client_package import verify_package

ROOT = Path(__file__).resolve().parents[2]
PROBE = ROOT / "examples/article/testdata/browser/explorer_probe.js"
VERSION_PROBE = PROBE.with_name("version_client_probe.js")
IDENTITY_EXPLORER = PROBE.with_name("identity_explorer_probe.js")
ACCOUNT_LOCALE = PROBE.with_name("account_locale_probe.js")
SCHEMA = ROOT / "api/openapi/consumertest/testdata/client/specs/articlesession.json"
SDK = ROOT / "examples/article/browser-client"
METHOD_REFERENCE = ROOT / "api/viewset/testdata/article-methods-drf318.json"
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
    require(set(fixture) == {"origin", "editor", "reader", "group_reader", "assets"}, "unexpected fixture configuration")
    assets = Path(fixture["assets"]).resolve(strict=True)
    require(assets.is_dir() and not list(assets.iterdir()), "expected the independent browser app's empty build directory")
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
    session_name = "godj-article-" + secrets.token_hex(5)
    with tempfile.TemporaryDirectory(prefix="article-explorer-") as temporary:
        scratch = Path(temporary)
        config = scratch / "cli.json"
        config.write_text(json.dumps({"browser": {"browserName": "chromium", "isolated": True,
            "launchOptions": {"executablePath": chromium, "headless": True},
            "contextOptions": {"extraHTTPHeaders": {"Accept-Language": "en-US"}, "viewport": {"width": 1440, "height": 1000}}},
            "outputDir": str(scratch), "outputMode": "stdout", "timeouts": {"action": 10000, "navigation": 20000}}))

        def browser(*args):
            completed = subprocess.run(["node", str(cli), "-s=" + session_name, *map(str, args)], cwd=scratch,
                                       env=os.environ | {"CI": "1", "NO_UPDATE_NOTIFIER": "1"},
                                       capture_output=True, text=True, timeout=100)
            text = completed.stdout
            if completed.returncode or re.search(r"^### Error\b", text, re.MULTILINE):
                # The CLI can echo the run-code source. Only publish the error
                # section, with the two disposable passwords removed.
                detail = text.partition("### Error")[2].partition("### Ran Playwright code")[0].strip()
                if not detail:
                    detail = completed.stderr.strip() or text.partition("### Ran Playwright code")[0].strip()
                detail = detail[:1200]
                for key in ("editor", "reader", "group_reader"):
                    detail = detail.replace(fixture[key], "(redacted)")
                raise ValueError(f"Chromium {args[0]} exited {completed.returncode} (stdout {len(text)}, stderr {len(completed.stderr)}): {detail}")
            return text

        def probe(source, options):
            script = scratch / "run.js"
            script.write_text("async (page) => { try { return {result: await (" + source.read_text() + ")(page, " + json.dumps(options) +
                              ")}; } catch (error) { return {reason: String(error.message).slice(0, 700)}; } }")
            response = result_document(browser("run-code", "--filename", script))
            if "result" not in response:
                reason = response.get("reason", "missing result")
                for key in ("editor", "reader", "group_reader"):
                    reason = reason.replace(fixture[key], "(redacted)")
                raise ValueError(source.name + " " + options.get("phase", "explore") + ": " + reason)
            return response["result"]

        try:
            browser("open", fixture["origin"] + "/admin/login/", "--config=" + str(config))
            browser("snapshot")
            locales = probe(ACCOUNT_LOCALE, {"origin": fixture["origin"]})
            (output / "account-locale.json").write_text(json.dumps(locales, ensure_ascii=False, indent=2) + "\n")
            result = probe(PROBE, {k: fixture[k] for k in ("origin", "editor", "reader")})
            require(result["browser_version"] == expected, "actual Chromium version differs")
            versions = probe(VERSION_PROBE, {"phase": "prepare"})
            (output / "openapi-v1.json").write_bytes(versions.pop("v1_document").encode("utf-8"))
            (assets / "openapi.json").write_bytes(versions.pop("document").encode("utf-8"))
            identity = output / "openapi-identity.json"
            identity.write_bytes(versions.pop("identity_document").encode("utf-8"))
            typescript = Path(os.environ.get("GODJ_BROWSER_TYPESCRIPT_TOOLS", ROOT / "api/openapi/typescript"))
            package = json.loads(subprocess.check_output(
                ["node", typescript / "verify-client.mjs", ROOT, assets, "article", identity], cwd=ROOT, text=True, timeout=150))
            require(package["schema_sha256"] == digest(assets / "openapi.json"), "package did not use the live v2 schema")
            for generated, artifact in (("openapi.json", "openapi-v2.json"), ("client.tgz", "client.tgz"),
                                        ("consumer.js", "consumer.js"), ("identity.ts", "identity.ts")):
                shutil.copyfile(assets / generated, output / artifact)
            consumed = probe(VERSION_PROBE, {"phase": "consume", "v1_id": versions["v1_id"]})
            (output / "group-requests.json").write_text(json.dumps(consumed.pop("group_requests"), indent=2) + "\n")
            result["versions"] = versions | consumed
            result["package"] = package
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
            observed = probe(IDENTITY_EXPLORER, {"group_reader": fixture["group_reader"]})
            require(observed.pop("document").encode() == identity.read_bytes(),
                    "the explorer and the independent client fetched different Identity documents")
            (output / "identity-explorer.json").write_text(json.dumps(observed, indent=2) + "\n")
        finally:
            browser("close")
    (output / "openapi.json").write_bytes(result.pop("document").encode("utf-8"))
    for screenshot in ("desktop.png", "mobile.png"):
        require((output / screenshot).read_bytes().startswith(b"\x89PNG\r\n\x1a\n"), "missing screenshot")
    receipt = {"source_checkout": git("HEAD"), "source_tree": git("HEAD^{tree}"), "cli_version": cli_version, "core_version": core_version,
               "probe_sha256": digest(PROBE), "version_probe_sha256": digest(VERSION_PROBE),
               "identity_explorer_sha256": digest(IDENTITY_EXPLORER), "account_locale_sha256": digest(ACCOUNT_LOCALE),
               "browser_closed": True, "mobile_form": True,
               "files": {p: digest(output / p) for p in ("openapi.json", "openapi-v1.json", "openapi-v2.json", "openapi-identity.json",
                                                          "identity.ts", "group-requests.json", "identity-explorer.json", "account-locale.json",
                                                          "consumer.js", "client.tgz", "desktop.png", "mobile.png")}, **result}
    (output / "browser.json").write_text(json.dumps(receipt, indent=2) + "\n")


def verify_method_discovery(versions, article_id, document):
    collection = "/api/v2/articles/"
    detail = collection + str(article_id) + "/"
    missing = collection + "9223372036854775807/"
    observation = versions["sdk"]["discovery"]
    for path, key in ((collection, "list_allow"), (collection + "{id}/", "detail_allow")):
        methods = sorted(name.upper() for name, operation in document["paths"][path].items()
                         if isinstance(operation, dict) and "operationId" in operation)
        require("HEAD" in methods and "OPTIONS" in methods and observation[key] == ", ".join(methods),
                "OPTIONS Allow differs from the served routes")
    paths = {"collection": collection, "existing": detail, "long_search": collection + "?search=" + "x" * 65,
             "bad_page": collection + "?page=bad", "absent": missing, "guest": collection,
             "collection_metadata": collection, "absent_metadata": missing, "guest_metadata": collection}
    cases = read(METHOD_REFERENCE)["cases"]
    require([case["case"] for case in cases] == list(paths), "incomplete session method reference")
    expected = [[case["method"], paths[case["case"]], case["status"]] for case in cases]
    require(versions["method_requests"] == expected, "browser request or status differs from the DRF reference")
    heads = [case for case in cases if case["method"] == "HEAD"]
    reference = {case["case"]: case for case in cases}
    require(observation["heads"] == [case["status"] for case in heads] and
            observation["empty_heads"] is True and all(case["empty"] for case in heads) and
            observation["session_csrf"] is True and reference["collection"]["session_csrf"] is True and
            observation["anonymous_options"] == reference["guest_metadata"]["code"] and
            observation["list_allow"].split(", ") == reference["collection_metadata"]["allow"] and
            observation["detail_allow"].split(", ") == reference["absent_metadata"]["allow"],
            "SDK method discovery differs from the DRF session reference")


def verify_group_revision(versions, group, package, output):
    expected_operations = read(SDK / "identity-operations.json")
    schema = read(output / "openapi-identity.json")
    root = "/api/identity/groups/"
    detail = root + "{id}/"
    operations = [schema["paths"][path][method] for path, method in ((root, "get"), (detail, "get"), (detail, "patch"))]
    header = [p for p in operations[-1]["parameters"] if p["in"] == "header"]
    require([o["operationId"] for o in operations] == expected_operations and len(header) == 1 and
            header[0]["name"] == "If-Revision" and header[0]["required"] is True and
            header[0]["schema"].get("maximum") == (1 << 63) - 2 and
            operations[-1]["responses"]["200"]["headers"]["Revision"]["schema"]["maximum"] == (1 << 63) - 1,
            "the browser did not use the published revision contract")
    require(digest(output / "identity.ts") == digest(SDK / "src/identity.ts") and
            package.get("identity_client") == {"operations": expected_operations, "schema_sha256": digest(output / "openapi-identity.json"),
            "source_sha256": digest(output / "identity.ts"), "consumer_sha256": digest(VERSION_PROBE.with_name("identity_consumer.ts"))},
            "different generated identity client or external browser app")
    require(isinstance(group, dict) and type(group.get("id")) is int and group["id"] > 0 and
            type(group.get("original")) is int and group["original"] == (1 << 53) + 1 and
            type(group.get("saved")) is int and group["saved"] == group["original"] + 1 and group.get("name") == "Browser revision saved",
            "the reopened group did not preserve the confirmed edit")
    pk, original, saved = (str(group[k]) for k in ("id", "original", "saved"))
    path = root + pk + "/"
    require(versions.get("group") == {"id": pk, "original": original, "saved": saved, "name": group["name"], "conflict": "revision_conflict"} and
            read(output / "group-requests.json") == [["GET", root, 200, None, None], ["GET", path, 200, None, original],
                ["GET", path, 200, None, original], ["PATCH", path, 200, original, saved], ["PATCH", path, 412, original, None],
                ["GET", path, 200, None, saved]], "group requests, revision headers or committed state differ")


def verify_identity_explorer(observation, native, access):
    require(set(observation) == {"page_status", "schema_status", "requests", "id", "initial", "saved", "name", "conflict", "group_reader"}
            and isinstance(observation["requests"], list), "invalid Identity explorer observation")
    denied = {"guest": [[403, "not_authenticated"]] * 2, "article_reader": [[403, "permission_denied"]] * 2}
    reader = observation["group_reader"]
    require(access == denied and (observation["page_status"], observation["schema_status"]) == (200, 200) and
            reader == {"page_status": 200, "schema_status": 200, "article_status": 403, "write_form": False} and reader["write_form"] is False,
            "the Identity page and document disagree on account access")
    group = native["explorer_group"]
    require(set(group) == {"id", "original", "saved", "name"} and
            type(group["id"]) is int and 0 < group["id"] < 1 << 63 and group["id"] != native["group"]["id"] and
            type(group["original"]) is int and group["original"] == (1 << 53) + 1 and
            type(group["saved"]) is int and group["saved"] == group["original"] + 1 and group["name"] == "Explorer revision saved",
            "the reopened Identity group differs from the confirmed form edit")
    pk, original, saved = (str(group[k]) for k in ("id", "original", "saved"))
    collection = "/api/identity/groups/"
    path = collection + pk + "/"
    expected = [("editor", "GET", collection, 200, None, None), ("editor", "GET", path, 200, None, original),
                ("editor", "PATCH", path, 200, original, saved), ("editor", "PATCH", path, 412, original, None),
                ("editor", "GET", path, 200, None, saved), ("group_reader", "GET", path, 200, None, saved)]
    require((observation["id"], observation["initial"], observation["saved"], observation["name"], observation["conflict"]) ==
            (pk, original, saved, group["name"], "revision_conflict") and len(observation["requests"]) == len(expected),
            "missing Identity explorer result or request")
    for call, (role, method, url, status, sent, revision) in zip(observation["requests"], expected, strict=True):
        require(call == {"role": role, "method": method, "path": url, "status": status, "sent": sent, "received": revision,
                         "displayed": revision, "csrf_received": method == "GET"} and type(call["csrf_received"]) is bool,
                "revision in the form, HTTP request, response or displayed header differs")


def verify_account_locales(observed):
    reference = {c["name"]: c for c in read(ROOT / "i18n/testdata/django61-language.json")["cases"]}
    require(set(observed) == {"en", "ko"}, "expected both account browser locales")
    for lang, case, user, password, other in (("en", "default", "Username", "Password", "ko"),
                                               ("ko", "regional", "사용자 이름", "비밀번호", "en")):
        value = observed[lang]
        want = reference[case]
        require(value["first"] == {"status": 200, "language": lang, "header": lang,
                "vary": ["accept-language", "cookie"], "title": want["sign_in"], "submit": want["sign_in"],
                "username_label": user, "password_label": password, "csrf_present": True}, "wrong localized account form: " + lang)
        require(value["rejected"] == {"status": 200, "header": lang, "language": lang, "code": "required",
                "text": want["required"], "echoed": "Reader <example> & guest", "cache": "no-store"}
                and value["missing_token"] == 403, "localized validation or CSRF differs: " + lang)
        require(value["cookie"] == {"language": other, "header": other, "title": observed[other]["first"]["title"]},
                "account language cookie did not override the browser preference")
    require(observed["en"]["api"] == observed["ko"]["api"] == {"status": 403, "code": "not_authenticated"},
            "canonical guest account API error differs")


def verify(output):
    row, receipt = read(output / "native.json"), read(output / "browser.json")
    require((receipt["source_checkout"], receipt["source_tree"]) == (git("HEAD"), git("HEAD^{tree}")), "browser executed a different tree")
    require(receipt["probe_sha256"] == digest(PROBE) and receipt["version_probe_sha256"] == digest(VERSION_PROBE) and
            receipt["identity_explorer_sha256"] == digest(IDENTITY_EXPLORER) and receipt["account_locale_sha256"] == digest(ACCOUNT_LOCALE) and
            receipt["browser_closed"] is True and receipt["mobile_form"] is True,
            "browser run is incomplete")
    require(set(receipt["files"]) == {"openapi.json", "openapi-v1.json", "openapi-v2.json", "openapi-identity.json", "identity.ts", "group-requests.json",
                                     "identity-explorer.json", "account-locale.json", "consumer.js", "client.tgz", "desktop.png", "mobile.png"} and
            all(digest(output / p) == wanted for p, wanted in receipt["files"].items()), "browser files differ")
    verify_account_locales(read(output / "account-locale.json"))
    require((output / "openapi.json").read_bytes() == SCHEMA.read_bytes(), "served schema differs from the SDK input")
    require((output / "openapi-v2.json").read_bytes() == SCHEMA.with_name("articlev2session.json").read_bytes() and
            read(output / "openapi-v1.json")["info"]["version"] == "v1", "wrong version document")
    package, versions = receipt["package"], receipt["versions"]
    verify_group_revision(versions, row.get("group"), package, output)
    verify_identity_explorer(read(output / "identity-explorer.json"), row, receipt["identity_access"])
    verify_package(package, SDK.parent, output, output / "openapi-v2.json")
    require(package["operations"] == read(SDK / "operations.json") and package["wire_checks"] ==
            ["exact Article ID", "typed 429 and retry header", "v2 page requires its version fields",
             "HEAD retains representation headers and empty status bodies", "HEAD rejects bytes undeclared status and unexpected input",
             "OPTIONS validates its declared method representation"], "installed browser package differs")
    reference = read(ROOT / "api/openapi/browse/testdata/session-forms-drf318.json")
    require(receipt["login_titles"] == {"reader": "Article administration login", "editor": "Article administration login"},
            "the Article Admin title was missing from an account login")
    require(receipt["guest"] == [reference["anonymous_status"]] * 2 and receipt["roles"] == reference["roles"] and
            receipt["missing_csrf"] == {"status": 403, "code": "csrf_rejected"}, "browser and DRF form or admission outcomes differ")
    edited, removed, paging = receipt["edited"], receipt["removed_id"], receipt["paging_id"]
    ids = [edited["id"], removed, paging]
    require(all(type(value) is int and value > 0 for value in ids) and len(set(ids)) == 3 and
            edited["title"] == "Article from API explorer" and edited["published"] is True and edited["summary"] is None and
            row["rows"][edited["title"]] == edited["id"], "wrong persisted Article")
    sdk = versions["sdk"]
    v1, v2 = row["rows"]["Version one from explorer"], row["rows"]["Version two from installed client"]
    verify_method_discovery(versions, v1, read(output / "openapi-v2.json"))
    require(row["total"] == len(row["rows"]) == len(set(row["rows"].values())) == 3 and
            versions["versions"] == ["v1", "v2", "Unversioned"] and versions["v1_id"] == sdk["v1_id"] == str(v1) and
            sdk["v2_id"] == str(v2) and versions["location"] == f"/api/v1/articles/{v1}/" and sdk["location"] == f"/api/v2/articles/{v2}/" and
            sdk["pages"] == ["1", "2"] and sdk["count"] == "3" and versions["v1_status"] == versions["v2_status"] == sdk["denied"] == 429 and
            versions["retry_after"] == sdk["retry_after"] == "60", "versioned HTTP, generated client or durable rows differ")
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
