import json
from pathlib import Path
import platform
import unittest

from conformance.runners.django.template_join_reference import observe


class TemplateJoinReferenceTests(unittest.TestCase):
    def test_join_html_and_filter_arguments(self):
        root = Path(__file__).resolve().parents[4]
        recorded = json.loads((root / "templates/testdata/join-django61.json").read_bytes())
        observed = observe()
        self.assertEqual(observed.pop("python"), platform.python_version())
        self.assertEqual(recorded.pop("python"), "3.14.10")
        self.assertEqual(observed, recorded)
