import json
from pathlib import Path
import platform
import unittest

from conformance.runners.django.template_language_inventory import observe


class TemplateLanguageInventoryTests(unittest.TestCase):
    def test_default_libraries_match_the_pinned_language_inventory(self):
        root = Path(__file__).resolve().parents[4]
        recorded = json.loads((root / "templates/testdata/django61-builtins.json").read_bytes())
        actual = observe()
        self.assertEqual(recorded.pop("python"), "3.14.10")
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(actual, recorded)
