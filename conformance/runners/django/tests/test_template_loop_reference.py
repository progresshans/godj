import json
from pathlib import Path
import platform
import unittest

from conformance.runners.django.template_loop_reference import observe


class TemplateLoopReferenceTests(unittest.TestCase):
    def test_loop_metadata_order_and_scope(self):
        root = Path(__file__).resolve().parents[4]
        expected = json.loads((root / "templates/testdata/for-loops-django61.json").read_bytes())
        actual = observe()
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual, expected)
