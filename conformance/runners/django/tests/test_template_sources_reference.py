import json
from pathlib import Path
import platform
import unittest

from conformance.runners.django.template_sources_reference import observe


class TemplateSourceReferenceTests(unittest.TestCase):
    def test_priority_and_cross_source_references(self):
        root = Path(__file__).resolve().parents[4]
        saved = json.loads((root / "templates/testdata/sources-django61.json").read_bytes())
        result = observe()
        self.assertEqual(result, observe(reverse=True))
        self.assertEqual(result.pop("python"), platform.python_version())
        self.assertEqual(saved.pop("python"), "3.14.10")
        self.assertEqual(result, saved)
