"""Build the validation-only GNU catalogs from the pinned Django distribution."""
import argparse
import gettext
import hashlib
import io
import json
from pathlib import Path
import subprocess
import tempfile
from zipfile import ZIP_STORED, ZipFile, ZipInfo

import django

ROOT = Path(__file__).resolve().parents[3]
LOCALE = ROOT / "forms/locale"
ARCHIVE = LOCALE / "validation-django61.zip"


def command(args, data=None):
    result = subprocess.run(args, input=data, capture_output=True)
    if result.returncode:
        raise RuntimeError(f"{args[0]} exited {result.returncode}: {result.stderr.decode(errors='replace')[-1500:]}")
    return result.stdout


def catalog_bytes():
    if django.get_version() != "6.1":
        raise ValueError("expected Django 6.1")
    source = Path(django.__file__).parent / "conf/locale"
    out = io.BytesIO()
    with tempfile.TemporaryDirectory() as tmp, ZipFile(out, "w", ZIP_STORED) as archive:
        header = Path(tmp) / "header.po"
        for path in sorted(source.glob("*/LC_MESSAGES/django.mo")):
            region = path.parents[1].name
            with path.open("rb") as file:
                metadata = gettext.GNUTranslations(file).info()
            rule = metadata.get("plural-forms", "nplurals=2; plural=(n != 1);")
            # Several upstream Language headers use POSIX aliases. The folder
            # identifies the actual installed Django language (e.g. sr_Latn).
            header.write_text('msgid ""\nmsgstr ""\n' + "".join(json.dumps(v + "\n") + "\n" for v in (
                "Language: " + region.replace("_", "-"), "Content-Type: text/plain; charset=UTF-8",
                "Plural-Forms: " + rule)), encoding="utf-8")
            original = command(["msgunfmt", path])
            selected = command(["msgcomm", "--to-code=UTF-8", "--more-than=1", "--no-location",
                                "-", LOCALE / "validation.pot"], original)
            supplement = LOCALE / region / "LC_MESSAGES/validation.po"
            roots = [header, supplement] if supplement.exists() else [header]
            merged = command(["msgcat", "--force-po", "--use-first", "--to-code=UTF-8", *roots, "-"], selected)
            compiled = command(["msgfmt", "--no-hash", "--endianness=little", "-o", "-", "-"], merged)
            entry = ZipInfo(region + "/LC_MESSAGES/validation.mo", (1980, 1, 1, 0, 0, 0))
            entry.create_system = 3
            entry.external_attr = 0o100644 << 16
            archive.writestr(entry, compiled)
    return out.getvalue()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    data = catalog_bytes()
    if args.check:
        if data != ARCHIVE.read_bytes():
            raise SystemExit("validation catalog archive is stale")
        with ZipFile(io.BytesIO(data)) as archive:
            print(f"Verified {len(archive.namelist())} validation catalogs, {len(data)} bytes, SHA-256 {hashlib.sha256(data).hexdigest()}")
    else:
        ARCHIVE.write_bytes(data)
