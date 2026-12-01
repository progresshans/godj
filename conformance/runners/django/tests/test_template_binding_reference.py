import json
from pathlib import Path
import platform
import unittest

from conformance.runners.django.template_binding_reference import observe


class TemplateBindingReferenceTests(unittest.TestCase):
    def test_bindings_and_isolated_includes(self):
        root = Path(__file__).resolve().parents[4]
        expected = json.loads((root / "templates/testdata/bindings-django61.json").read_bytes())
        actual = observe()
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual, expected)
