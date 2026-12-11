import json
from pathlib import Path
import subprocess
import sys
import unittest


class ProjectGettextReferenceTests(unittest.TestCase):
    def test_public_django_catalog_lookups_match_the_library_desk(self):
        root = Path(__file__).resolve().parents[4]
        actual = subprocess.check_output(
            [sys.executable, "-B", "-m", "conformance.runners.django.project_gettext_reference"], cwd=root
        )
        expected = root / "examples/localized/testdata/django61-catalog.json"
        self.assertEqual(json.loads(actual), json.loads(expected.read_bytes()))

    def test_plural_forms_match_every_installed_django_core_catalog(self):
        root = Path(__file__).resolve().parents[4]
        actual = subprocess.check_output(
            [
                sys.executable,
                "-B",
                "-m",
                "conformance.runners.django.project_gettext_reference",
                "--plural-rules",
            ],
            cwd=root,
        )
        expected = root / "internal/gettextcatalog/testdata/django61-plurals.json"
        self.assertEqual(json.loads(actual), json.loads(expected.read_bytes()))
