import json
from pathlib import Path
import platform
import unittest

from conformance.runners.django.template_firstof_reference import observe


class TemplateFirstOfReferenceTests(unittest.TestCase):
    def test_selection_rendered_assignment_and_scopes(self):
        root = Path(__file__).resolve().parents[4]
        expected = json.loads((root / "templates/testdata/firstof-django61.json").read_bytes())
        result = observe()
        self.assertEqual(result, observe(reverse=True))
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(result.pop("python"), platform.python_version())
        self.assertEqual(result, expected)
