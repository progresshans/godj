import json
import platform
import subprocess
import sys
import unittest
from pathlib import Path


class OptionalOutputReferenceTests(unittest.TestCase):
    def test_missing_and_explicit_response_values(self):
        root = Path(__file__).resolve().parents[4]
        result = subprocess.run([sys.executable, "-W", "error", "-m", "conformance.runners.django.optional_output_reference"],
                                cwd=root, capture_output=True, check=True, timeout=30)
        self.assertEqual(result.stderr, b"")
        actual = json.loads(result.stdout)
        expected = json.loads((root / "api/output/testdata/field-presence-drf318.json").read_bytes())
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual, expected)
        self.assertEqual(set(actual["wire"]), {"absent", "null_and_false", "empty_and_false"})
