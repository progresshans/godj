import json
from pathlib import Path
import platform
import subprocess
import sys
import unittest


class BrowsableReferenceTests(unittest.TestCase):
    def observed(self, filename, *arguments):
        root = Path(__file__).resolve().parents[4]
        run = subprocess.run([sys.executable, "-W", "error", "-m", "conformance.runners.django.browsable_reference", *arguments],
                             cwd=root, capture_output=True, check=True, timeout=30)
        self.assertEqual(run.stderr, b"")
        actual = json.loads(run.stdout)
        expected = json.loads((root / "api/openapi/browse/testdata" / filename).read_bytes())
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual, expected)
        return actual

    def test_account_forms_csrf_and_stored_write(self):
        actual = self.observed("session-forms-drf318.json")
        self.assertEqual(actual["stored"], ["editor group"])

    def test_model_permissions_and_object_queryset_scope(self):
        actual = self.observed("object-scope-drf318.json", "--object-scope")
        self.assertEqual(actual["visible"], ["Selected"])
        self.assertEqual(actual["stored"], ["Renamed", "Outside"])
