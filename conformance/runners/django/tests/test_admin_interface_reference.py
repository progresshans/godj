"""Reproduce the stock Admin captions on the active Python interpreter."""
import json
from pathlib import Path
import subprocess
import sys
import unittest

ROOT = Path(__file__).resolve().parents[4]


class AdminInterfaceReferenceTests(unittest.TestCase):
    def test_stock_captions_on_mounted_admin_pages(self):
        observed = subprocess.check_output(
            [sys.executable, "-B", "-m", "conformance.runners.django.admin_interface_reference"], cwd=ROOT
        )
        self.assertEqual(json.loads(observed), json.loads((ROOT / "admin/testdata/django61-interface.json").read_bytes()))
