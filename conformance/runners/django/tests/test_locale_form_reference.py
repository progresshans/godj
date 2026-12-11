"""Re-observe Django's supported formats and the actual public form results."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[4]


def observe(kind):
    with tempfile.TemporaryDirectory() as directory:
        dest = Path(directory) / "observed"
        subprocess.run([sys.executable, "-B", "-m", "conformance.runners.django.locale_format_reference",
                        kind, str(dest)], cwd=ROOT, check=True)
        return dest.read_bytes()


def expand_datetime(suite):
    results = {}
    for row in suite["results"]:
        for scope in row["scopes"]:
            for tag in scope["tags"]:
                if tag in results or scope["grouped"]:
                    raise ValueError("duplicated datetime observation")
                results[tag] = dict(zip(suite["inputs"], row["values"], strict=True))
    return results


class LocaleFormReferenceTests(unittest.TestCase):
    def test_runtime_format_table_comes_from_installed_django(self):
        self.assertEqual(observe("data"), (ROOT / "i18n/formats_data.go").read_bytes())

    def test_localized_forms_match_the_installed_python_and_django(self):
        actual = json.loads(observe("forms"))
        expected = json.loads((ROOT / "forms/testdata/localized-django61.json").read_bytes())
        if sys.version_info[:2] < (3, 14):
            # Pinned 3.12/3.13 fromisoformat interprets the partial "15.04"
            # as fractional seconds, and does not accept 24:00. Only these
            # two raw inputs differ from the product's 3.14.10 reference.
            older = expand_datetime(expected["fields"].pop("datetime"))
            for values in older.values():
                values["2026-12-11 15.04"] = "2026-12-11T15:00:00.040000Z"
                values["2026-12-11T24:00"] = "!invalid"
            self.assertEqual(expand_datetime(actual["fields"].pop("datetime")), older)
        self.assertEqual(actual, expected)
