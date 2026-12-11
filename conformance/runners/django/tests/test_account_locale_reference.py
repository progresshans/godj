import json
from pathlib import Path
import subprocess
import sys
import unittest

ROOT = Path(__file__).resolve().parents[4]


class AccountLocaleTests(unittest.TestCase):
    def test_stored_user_language_and_timezone(self):
        raw = subprocess.check_output([sys.executable, "-B", "-m", "conformance.runners.django.account_locale_reference"], cwd=ROOT)
        expected = ROOT / "i18n/testdata/django61-account-preferences.json"
        self.assertEqual(json.loads(raw), json.loads(expected.read_bytes()))
