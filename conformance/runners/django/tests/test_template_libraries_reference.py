import json
from pathlib import Path
import platform
import unittest

from conformance.runners.django.template_libraries_reference import observe


class TemplateLibraryReferenceTests(unittest.TestCase):
    def test_custom_filter_loading_and_scope(self):
        root = Path(__file__).resolve().parents[4]
        reference = json.loads((root / "templates/testdata/libraries-django61.json").read_bytes())
        live = observe()
        self.assertEqual(reference.pop("python"), "3.14.10")
        self.assertEqual(live.pop("python"), platform.python_version())
        self.assertEqual(live, reference)
