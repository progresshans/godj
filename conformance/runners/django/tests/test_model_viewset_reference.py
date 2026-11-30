import json
from pathlib import Path
import platform
import subprocess
import sys
import unittest


class ModelViewsetReferenceTests(unittest.TestCase):
    def test_article_crud_custom_actions_and_reversed_paths(self):
        root = Path(__file__).resolve().parents[4]
        observed = subprocess.run([sys.executable, "-W", "error", "-m", "conformance.runners.django.model_viewset_reference"],
                                  cwd=root, capture_output=True, check=True, timeout=30)
        self.assertEqual(observed.stderr, b"")
        actual = json.loads(observed.stdout)
        expected = json.loads((root / "api/viewset/testdata/router-drf318.json").read_bytes())
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual, expected)
        self.assertEqual(actual["routes"]["detail"]["actions"], {
            "get": "retrieve", "patch": "partial_update", "put": "update", "delete": "destroy",
        })
        observed = {row["case"]: row for row in actual["observations"]}
        self.assertEqual(len(observed), 14)
        self.assertEqual(observed["detail_action"]["rows"], [[1, "replaced", True, "partial"]])
        self.assertEqual((observed["action_permission"]["status"], observed["wrong_detail_method"]["status"]), (403, 405))
        self.assertEqual(observed["deleted_detail"]["rows"], [])
