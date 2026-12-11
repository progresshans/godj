import json
from pathlib import Path
import subprocess
import sys
import unittest


class RequestLanguageReferenceTests(unittest.TestCase):
    def test_locale_middleware_and_account_gettext_match_recorded_requests(self):
        root = Path(__file__).resolve().parents[4]
        actual = subprocess.check_output(
            [sys.executable, "-B", "-m", "conformance.runners.django.request_language_reference"], cwd=root,
        )
        self.assertEqual(json.loads(actual), json.loads((root / "i18n/testdata/django61-language.json").read_bytes()))
