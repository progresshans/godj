"""Regenerate reader data and independent final output with the installed Django."""
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[4]


class LocaleDisplayReferenceTests(unittest.TestCase):
    def test_named_formats_and_actual_rendered_output(self):
        with tempfile.TemporaryDirectory() as tmp:
            for kind, tracked in (("data", "i18n/display_data.go"),
                                  ("reference", "i18n/testdata/django61-display.json")):
                with self.subTest(kind=kind):
                    path = Path(tmp) / kind
                    subprocess.run([sys.executable, "-B", "-m", "conformance.runners.django.locale_display_reference",
                                    kind, path], cwd=ROOT, check=True)
                    self.assertEqual(path.read_bytes(), (ROOT / tracked).read_bytes())
