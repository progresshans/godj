import json
from pathlib import Path
import platform
import unittest

from conformance.runners.django.template_default_reference import observe


class TemplateDefaultReferenceTests(unittest.TestCase):
    def test_missing_null_and_filter_arguments(self):
        root = Path(__file__).resolve().parents[4]
        expected = json.loads((root / "templates/testdata/default-values-django61.json").read_bytes())
        actual = observe()
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual, expected)
