import json
from pathlib import Path
import platform
import subprocess
import sys
import unittest


class ModelViewsetReferenceTests(unittest.TestCase):
    def test_session_head_and_options(self):
        root = Path(__file__).resolve().parents[4]
        run = subprocess.run([sys.executable, "-W", "error", "-m", "conformance.runners.django.model_viewset_reference",
                              "--session-methods"], cwd=root, capture_output=True, check=True, timeout=30)
        self.assertEqual(run.stderr, b"")
        actual = json.loads(run.stdout)
        expected = json.loads((root / "api/viewset/testdata/article-methods-drf318.json").read_bytes())
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual, expected)
        cases = actual["cases"]
        self.assertEqual([case["status"] for case in cases], [200, 200, 400, 404, 404, 403, 200, 200, 403])
        self.assertTrue(all(case["empty"] for case in cases if case["method"] == "HEAD"))
        self.assertTrue(cases[0]["session_csrf"])
        self.assertEqual(cases[-1]["code"], "not_authenticated")

    def test_named_filter_diagnostics_and_pagination(self):
        root = Path(__file__).resolve().parents[4]
        capture = subprocess.run([sys.executable, "-W", "error", "-m",
                                  "conformance.runners.django.model_viewset_reference", "--filters"],
                                 cwd=root, check=True, capture_output=True, timeout=30)
        self.assertEqual(capture.stderr, b"")
        actual = json.loads(capture.stdout)
        expected = json.loads((root / "api/viewset/testdata/article-filters-drf318.json").read_bytes())
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual, expected)
        cases = {case["name"]: case for case in actual["cases"]}
        self.assertEqual(len(cases), 11)
        self.assertEqual(cases["unknown_names"]["diagnostics"], [
            {"field": "aa", "code": "unknown"}, {"field": "zz", "code": "unknown"}])
        self.assertEqual(cases["zero_page"]["detail_code"], "not_found")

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
