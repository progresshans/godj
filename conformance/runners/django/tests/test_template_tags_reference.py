import json
from pathlib import Path
import platform
import unittest

from conformance.runners.django.template_tags_reference import observe


class TemplateTagReferenceTests(unittest.TestCase):
    def test_arguments_output_and_assignment_scope(self):
        root = Path(__file__).resolve().parents[4]
        expected = json.loads((root / "templates/testdata/simple-tags-django61.json").read_bytes())
        actual = observe()
        self.assertEqual(actual, observe(reverse=True))
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(actual, expected)
