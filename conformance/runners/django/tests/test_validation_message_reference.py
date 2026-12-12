"""Re-run public field, formset and project overrides with the installed Django."""
import json
from pathlib import Path
import subprocess
import sys
import unittest

ROOT = Path(__file__).resolve().parents[4]


class ValidationMessageReferenceTests(unittest.TestCase):
    def test_field_formset_and_independent_project_errors(self):
        for args, expected in (([], "forms/testdata/validation-messages-django61.json"),
                               (["--project"], "examples/localized/testdata/django61-validation.json")):
            with self.subTest(expected=expected):
                raw = subprocess.check_output([sys.executable, "-B", "-m",
                                               "conformance.runners.django.validation_message_reference", *args],
                                              cwd=ROOT)
                self.assertEqual(json.loads(raw), json.loads((ROOT / expected).read_bytes()))
