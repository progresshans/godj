import json
from pathlib import Path
import platform
import subprocess
import sys
import unittest


class BrowsableReferenceTests(unittest.TestCase):
    def test_account_forms_csrf_and_stored_write(self):
        root = Path(__file__).resolve().parents[4]
        run = subprocess.run([sys.executable, "-W", "error", "-m", "conformance.runners.django.browsable_reference"],
                             cwd=root, capture_output=True, check=True, timeout=30)
        self.assertEqual(run.stderr, b"")
        actual = json.loads(run.stdout)
        expected = json.loads((root / "api/openapi/browse/testdata/session-forms-drf318.json").read_bytes())
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual, expected)
        self.assertEqual(actual["stored"], ["editor group"])
