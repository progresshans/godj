"""Exercise installed gettext commands and an independent, offline GoDj app."""

import argparse
import fcntl
from concurrent.futures import ThreadPoolExecutor
import gettext
import hashlib
import io
from html.parser import HTMLParser
import json
import os
from pathlib import Path
import re
import secrets
import selectors
import shutil
import subprocess
import tempfile
from urllib.error import HTTPError
from urllib.parse import urlencode
from urllib.request import Request, urlopen

from helpdesk_browser import result_document
from project_reference import source_identity

ROOT = Path(__file__).resolve().parents[2]
EXAMPLE = ROOT / "examples/localized"
REFERENCE = EXAMPLE / "testdata/django61-catalog.json"
VALIDATION_REFERENCE = EXAMPLE / "testdata/django61-validation.json"
DISPLAY_REFERENCE = ROOT / "i18n/testdata/django61-display.json"
PROBE = EXAMPLE / "testdata/browser.js"


def require(ok, message):
    if not ok:
        raise ValueError(message)


def checksum(data):
    return hashlib.sha256(data).hexdigest()


def run(args, *, cwd=ROOT, env=None, failure=None, timeout=360):
    proc = subprocess.run(args, cwd=cwd, env=env, text=True, capture_output=True, timeout=timeout)
    if failure is None:
        require(
            proc.returncode == 0,
            f"{Path(args[0]).name} {args[1]} exited {proc.returncode}: {proc.stderr[-1600:]}",
        )
    else:
        require(
            proc.returncode != 0 and failure in proc.stderr, f"expected {failure!r}: {proc.stderr[-800:]}"
        )
    return proc.stdout.strip()


def exercise_authoring(cli, app):
    def command(name, *args, failure=None):
        return run([cli, name, "--project", app, "--domain", "library", *args], failure=failure)

    command("makemessages", "--check")
    for locale in ("fr", "fr-CA", "pl"):
        command("compilemessages", "--check", "--locale", locale)
    command("makemessages", "--locale", "de")
    german = app / "locale/de/LC_MESSAGES/library.po"
    require(
        "Language: de" in german.read_text() and 'msgid_plural "books"' in german.read_text(),
        "new locale was not initialized",
    )
    command("compilemessages", "--check", "--locale", "de", failure="stale")
    require(not german.with_suffix(".mo").exists(), "check created a missing MO")
    # Use the generated Go from the previous source. Only the authored template
    # contains the new message when makemessages runs.
    view = app / "desk.templ"
    view.write_text(
        view.read_text().replace(
            "</main>", '<p id="added">{ loc.Gettext(messages, "New shelf") }</p>\n\t\t</main>'
        )
    )
    require("New shelf" not in (app / "desk_templ.go").read_text(), "test needs stale generated Go")
    po = app / "locale/pl/LC_MESSAGES/library.po"
    mo = po.with_suffix(".mo")
    original = po.read_bytes()
    command("makemessages", "--check", "--locale", "pl", failure="stale")
    require(po.read_bytes() == original, "check mode changed the translator file")
    command("makemessages", "--locale", "pl")
    updated = po.read_text()
    require(
        'msgstr "Wypożyczalnia"' in updated
        and 'msgstr[2] "książek"' in updated
        and "Last-Translator: GoDj contributors" in updated,
        "merge lost an existing translation, plural or header",
    )
    blank = 'msgid "New shelf"\nmsgstr ""'
    require(updated.count(blank) == 1, "authored template message was not extracted")
    po.write_text(updated.replace(blank, 'msgid "New shelf"\nmsgstr "Nowa półka"'))
    command("makemessages", "--check", "--locale", "pl")
    old_mo = mo.read_bytes()
    command("compilemessages", "--check", "--locale", "pl", failure="stale")
    require(mo.read_bytes() == old_mo, "stale compile check changed the last compiled file")
    command("compilemessages", "--locale", "pl")
    # A retired string keeps its translator note and obsolete PO entry, while
    # GNU msgfmt leaves obsolete and unreviewed fuzzy translations out of MO.
    retired = app / "retired.go"
    retired.write_text(
        'package main\nimport l "github.com/progresshans/godj/i18n"\nfunc old(m l.Messages) string { return l.Gettext(m, "Discarded stamp") }\n'
    )
    command("makemessages", "--locale", "pl")
    old_entry = 'msgid "Discarded stamp"\nmsgstr ""'
    require(po.read_text().count(old_entry) == 1, "missing temporary message")
    po.write_text(
        po.read_text().replace(
            old_entry, '# Keep this translator note.\nmsgid "Discarded stamp"\nmsgstr "Stara pieczęć"'
        )
    )
    retired.unlink()
    command("makemessages", "--locale", "pl")
    normal = po.read_text()
    require(
        '#~ msgid "Discarded stamp"' in normal and "Keep this translator note." in normal,
        "removed translation or note was lost",
    )
    po.write_text(normal.replace('msgid "New shelf"', '#, fuzzy\nmsgid "New shelf"'))
    command("compilemessages", "--locale", "pl")
    interim = gettext.GNUTranslations(io.BytesIO(mo.read_bytes()))
    require(
        interim.gettext("New shelf") == "New shelf"
        and interim.gettext("Discarded stamp") == "Discarded stamp",
        "unreviewed translation entered the compiled app",
    )
    po.write_text(normal)
    command("compilemessages", "--locale", "pl")
    saved_mo, saved_po = mo.read_bytes(), po.read_bytes()
    require(
        old_mo != saved_mo
        and gettext.GNUTranslations(io.BytesIO(saved_mo)).gettext("New shelf") == "Nowa półka",
        "new translation was not published in GNU format",
    )
    lock = os.open(po.parent, os.O_RDONLY)
    try:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        command("makemessages", "--locale", "pl", failure="busy")
        require(po.read_bytes() == saved_po, "concurrent writer changed the PO")
    finally:
        os.close(lock)
    po.write_text("not a gettext catalog\n")
    command("compilemessages", "--locale", "pl", failure="msgfmt")
    require(mo.read_bytes() == saved_mo, "bad PO replaced the last good MO")
    po.write_bytes(saved_po)
    saved_view = view.read_bytes()
    view.write_text("package main\ntempl invalid( {\n")
    command("makemessages", "--locale", "pl", failure="desk.templ")
    require(po.read_bytes() == saved_po, "bad template replaced the translator file")
    view.write_bytes(saved_view)
    command("compilemessages", "--check", "--locale", "pl")
    command("makemessages", "--check", "--locale", "pl")
    return {
        "initial_po": checksum(original),
        "merged_po": checksum(saved_po),
        "initial_mo": checksum(old_mo),
        "translated_mo": checksum(saved_mo),
        "bad_po_preserved_mo": True,
        "bad_template_preserved_po": True,
        "new_locale": "de",
        "obsolete_retained": True,
        "fuzzy_excluded": True,
        "writer_locked": True,
    }


class DeskHTML(HTMLParser):
    def __init__(self):
        super().__init__()
        self.field = None
        self.values = {"errors": [], "error_target": False}

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "html":
            self.values["lang"] = attrs["lang"]
        self.field = "title" if tag == "title" else attrs.get("id")
        if tag == "input" and attrs.get("name") == "count":
            self.values.update(input=attrs["value"], invalid=attrs.get("aria-invalid"), describedby=attrs.get("aria-describedby"))
        if tag == "input" and attrs.get("name") == "tz":
            self.values["input_zone"] = attrs["value"]
        if attrs.get("id") == "count-errors":
            self.values["error_target"] = True
        if "data-count-error" in attrs:
            self.field = "count_issue"
            self.values["errors"].append(dict(code=attrs["data-count-error"], language=attrs["lang"], text=""))
        if tag == "time" and self.field == "due":
            self.values.update(utc=attrs["data-value"], html_time=attrs["datetime"], zone=attrs["data-time-zone"], offset=attrs["data-utc-offset"])

    def handle_data(self, value):
        if self.field == "count_issue":
            self.values["errors"][-1]["text"] += value
        elif self.field:
            self.values[self.field] = self.values.get(self.field, "") + value

    def handle_endtag(self, tag):
        self.field = None


def http_row(base, case):
    params = {"count": case["count"]}
    if case["zone"] != "UTC":
        params["tz"] = case["zone"]
    req = Request(base + "/?" + urlencode(params), headers={"Accept-Language": case["locale"]})
    try:
        response = urlopen(req, timeout=12)
    except HTTPError as error:
        response = error
    with response:
        parsed = DeskHTML()
        parsed.feed(response.read().decode("utf-8"))
        return dict(
            parsed.values,
            locale=case["locale"],
            status=response.status,
            header=response.headers["Content-Language"],
        )


def verify_rows(rows, cases):
    require(len(cases) == len(rows) == 36, "wrong number of locale observations")
    expected = {(c["locale"], c["count"]): c for c in cases}
    require(len(expected) == 36, "duplicate reference observation")
    for row in rows:
        key = (row["locale"], row["count"])
        c = expected.pop(key, None)
        require(c is not None, f"unexpected or duplicate project page {key}")
        require(
            all(row[k] == c[k] for k in ("title", "action", "state", "books", "reserved")),
            f"wrong page for {c['locale']}/{c['count']}: {row}",
        )
        require(
            (row["due-label"], row["due"], row["utc"], row["html_time"], row["zone"], row["offset"])
            == (c["due_label"], c["text"], c["utc"], c["html_time"], c["zone"], c["offset"]),
            f"wrong deadline for {c['locale']}/{c['zone']}: {row}",
        )
        require(
            row["status"] == 200 and row["lang"].lower() == row["header"].lower() == c["locale"],
            "wrong HTTP language",
        )
        require(
            row["added"] == ("Nowa półka" if c["locale"] == "pl" else "New shelf"),
            "new translation did not reach the page",
        )
    require(not expected, "missing locale execution")


def validation_cases():
    data = json.loads(VALIDATION_REFERENCE.read_bytes())
    for name, expected in data["catalog_sha256"].items():
        require(checksum((EXAMPLE / "locale" / name).read_bytes()) == expected, "stale project validation catalog")
    return data["cases"]


def verify_validation(rows, cases):
    expected = {(c["locale"], c["input"]): c for c in cases}
    require(len(expected) == len(rows) == 16, "incomplete validation evidence")
    for row in rows:
        c = expected.pop((row["locale"], row["input"]), None)
        require(c is not None, "unexpected or duplicated validation submission")
        locale, code = c["locale"], c.get("code")
        lang = locale
        if locale == "fr-ca":
            lang = "fr-CA" if code == "invalid" else "fr"
        if locale == "es" and code == "required":
            lang = "en"
        errors = [dict(code=code, text=c["message"], language=lang)] if code else []
        require(row["errors"] == errors and row["status"] == (400 if code else 200),
                f"wrong localized form result for {locale}/{c['input']!r}: {row}")
        require(row["lang"].lower() == row["header"].lower() == locale and row["input_zone"] == "Asia/Seoul",
                "form lost its negotiated language or time zone")
        require(row.get("count") == c.get("count") and row["invalid"] == ("true" if code else None) and
                row["describedby"] == ("count-errors" if code else None) and row["error_target"] == bool(code),
                "field lost error association or showed an invalid result")
    require(not expected, "missing form submission")


def chromium(base, cases, tools, work):
    modules = tools.resolve(strict=True) / "node_modules"
    cli = modules / "@playwright/cli/playwright-cli.js"
    expected = next(
        r["browserVersion"]
        for r in json.loads((modules / "playwright-core/browsers.json").read_bytes())["browsers"]
        if r["name"] == "chromium"
    )
    binary = run(
        [
            "node",
            "-e",
            "process.stdout.write(require(process.argv[1]).chromium.executablePath())",
            str(modules / "playwright"),
        ]
    )
    session = "godj-gettext-" + secrets.token_hex(5)
    config = work / "browser.json"
    config.write_text(
        json.dumps(
            {
                "browser": {
                    "browserName": "chromium",
                    "isolated": True,
                    "launchOptions": {"executablePath": binary, "headless": True},
                },
                "outputDir": str(work),
                "outputMode": "stdout",
            }
        )
    )
    args = ["node", str(cli), "-s=" + session]
    probe = work / "probe.js"
    probe.write_text(
        "async (page) => ("
        + PROBE.read_text()
        + ")(page,"
        + json.dumps({"base": base, "cases": [{k: c[k] for k in ("locale", "count", "zone")} for c in cases]})
        + ")"
    )
    try:
        run([*args, "open", base, "--config=" + str(config)], cwd=work, timeout=100)
        answer = result_document(run([*args, "run-code", "--filename", str(probe)], cwd=work, timeout=150))
        require(answer["chromium"] == expected, "different Chromium build")
        verify_rows(answer["rows"], cases)
        verify_validation(answer["validation"], validation_cases())
        return answer
    finally:
        run([*args, "close"], cwd=work, timeout=60)


def serve(binary, cases, tools, work):
    with subprocess.Popen(
        [binary, "-listen", "127.0.0.1:0"],
        cwd=binary.parent,
        env={"PATH": "/no-runtime-tools", "LANG": "C"},
        text=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    ) as process:
        try:
            with selectors.DefaultSelector() as ready:
                ready.register(process.stdout, selectors.EVENT_READ)
                require(ready.select(20), "server readiness timeout")
            line = process.stdout.readline().strip()
            match = re.fullmatch(r"Library desk at (http://127\.0\.0\.1:[1-9][0-9]*)", line)
            if match is None:
                detail = process.stderr.read(600) if process.poll() is not None else line
                raise ValueError("library did not start: " + detail)
            base = match[1]
            try:
                with urlopen(base + "/?tz=unknown", timeout=12):
                    raise ValueError("unknown display zone accepted")
            except HTTPError as error:
                require(error.code == 400, f"invalid display zone returned {error.code}")
                error.close()
            with ThreadPoolExecutor(4) as pool:
                rows = list(pool.map(lambda c: http_row(base, c), cases))
            verify_rows(rows, cases)
            submissions = validation_cases()
            with ThreadPoolExecutor(4) as pool:
                validation_rows = list(pool.map(lambda c: http_row(base, dict(locale=c["locale"], count=c["input"],
                                                                               zone="Asia/Seoul")), submissions))
            verify_validation(validation_rows, submissions)
            return rows, validation_rows, chromium(base, cases, tools, work) if tools else None
        finally:
            process.terminate()
            try:
                process.wait(timeout=10)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()
                raise


def example_cases():
    cases = json.loads(REFERENCE.read_bytes())["cases"]
    deadlines = {(d["locale"], d["zone"]): d for d in json.loads(DISPLAY_REFERENCE.read_bytes())["desk"]}
    zones = ("UTC", "America/New_York", "Asia/Seoul")
    expected = {(locale, zone) for locale in ("en", "es", "fr-ca", "pl") for zone in zones}
    require(set(deadlines) == expected, "incomplete Django calendar reference")
    # Cover every language and zone in the existing 36 navigations.
    expanded = [c | deadlines[(c["locale"], zones[i % len(zones)])] for i, c in enumerate(cases)]
    require({(c["locale"], c["zone"]) for c in expanded} == expected, "incomplete app calendar coverage")
    return expanded


def exercise(output, tools):
    cases = example_cases()
    source = (
        source_identity()
        if os.environ.get("GITHUB_ACTIONS")
        else {
            "checkout": run(["git", "rev-parse", "HEAD"]),
            "tree": run(["git", "rev-parse", "HEAD^{tree}"]),
            "status": run(["git", "status", "--porcelain=v1"]),
        }
    )
    require(not output.exists(), "project message evidence already exists")
    with tempfile.TemporaryDirectory(prefix="godj-project-messages-") as temp:
        work = Path(temp)
        app = work / "independent library"
        shutil.copytree(EXAMPLE, app)
        cli = work / "godj"
        run(["go", "build", "-mod=readonly", "-trimpath", "-o", cli, "./cmd/godj"])
        run(
            [
                cli,
                "compilemessages",
                "--check",
                "--project",
                ROOT / "identity/account",
                "--locale",
                "ko",
                "--domain",
                "account",
            ]
        )
        run([cli, "makemessages", "--check", "--project", ROOT / "forms", "--domain", "validation"])
        run([cli, "makemessages", "--check", "--project", ROOT / "admin", "--domain", "admin"])
        directory = ROOT / "admin/locale"
        admin_template = directory / "admin.pot"
        admin_catalogs = {}
        for tag in ("en", "ko", "fr", "pl"):
            po = directory / tag / "LC_MESSAGES/admin.po"
            run(["msgcmp", "--no-fuzzy-matching", po, admin_template])
            run([cli, "compilemessages", "--check", "--project", ROOT / "admin", "--domain", "admin", "--locale", tag])
            admin_catalogs[tag] = checksum(po.with_suffix(".mo").read_bytes())
        run([cli, "compilemessages", "--check", "--project", ROOT / "admin/testdata/browser", "--domain", "admin", "--locale", "fr-CA"])
        regional_mo = ROOT / "admin/testdata/browser/locale/fr_CA/LC_MESSAGES/admin.mo"
        for tag in ("fr", "fr-CA", "pl"):
            run([cli, "compilemessages", "--check", "--project", app, "--domain", "validation", "--locale", tag])
        edits = exercise_authoring(cli, app)
        # A translator can also supply a big-endian GNU MO. Exercise a real
        # French parent fallback through it in the standalone deployed app.
        french = app / "locale/fr/LC_MESSAGES/library.po"
        big = subprocess.check_output(
            ["msgfmt", "--check", "--no-hash", "--endianness=big", "-o", "-", french]
        )
        require(big[:4] == bytes.fromhex("950412de"), "expected an independently compiled big-endian MO")
        french.with_suffix(".mo").write_bytes(big)
        edits["french_big_endian_mo"] = checksum(big)

        run(["go", "tool", "templ", "generate", "-path", app])
        env = os.environ | {
            "GOWORK": "off",
            "GOTOOLCHAIN": "local",
            "CGO_ENABLED": "0",
            "GOPROXY": "off",
            "GOSUMDB": "off",
        }
        run(["go", "mod", "init", "example.com/librarydesk"], cwd=app, env=env)
        run(
            [
                "go",
                "mod",
                "edit",
                "-require=github.com/progresshans/godj@v0.0.0",
                "-replace=github.com/progresshans/godj=" + str(ROOT),
            ],
            cwd=app,
            env=env,
        )
        run(["go", "list", "-mod=mod", "-deps", "."], cwd=app, env=env)
        binary = work / "deploy/library"
        binary.parent.mkdir()
        run(["go", "build", "-mod=readonly", "-trimpath", "-o", binary, "."], cwd=app, env=env)
        shutil.rmtree(app)
        rows, validation_rows, browser = serve(binary, cases, tools, work)
        data = {
            "source": source,
            "go": json.loads(
                run(["go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED"], env=env)
            ),
            "gettext": {
                tool: run([tool, "--version"]).splitlines()[0] for tool in ("msgfmt", "msgmerge", "msginit")
            },
            "reference_sha256": checksum(REFERENCE.read_bytes()),
            "display_reference_sha256": checksum(DISPLAY_REFERENCE.read_bytes()),
            "validation_reference_sha256": checksum(VALIDATION_REFERENCE.read_bytes()),
            "admin_template_sha256": checksum(admin_template.read_bytes()),
            "admin_catalogs_sha256": admin_catalogs,
            "admin_project_override_sha256": checksum(regional_mo.read_bytes()),
            "browser_probe_sha256": checksum(PROBE.read_bytes()),
            "edits": edits,
            "http": rows,
            "http_validation": validation_rows,
            "browser": browser,
        }
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n")
    print(
        f"Verified project gettext commands, offline site, {len(rows)} HTTP display cases and {len(validation_rows)} form submissions"
        + (f", {len(browser['rows'])} Chromium display cases and {len(browser['validation'])} submissions." if browser else ".")
    )


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--node-tools", type=Path)
    args = parser.parse_args()
    exercise(args.output, args.node_tools)
