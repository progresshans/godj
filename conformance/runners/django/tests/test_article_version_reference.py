import json
import platform
import subprocess
import sys
import unittest
from pathlib import Path


class ArticleVersionTests(unittest.TestCase):
    def test_url_versions_reverse_and_page_representation(self):
        root = Path(__file__).resolve().parents[4]
        run = subprocess.run([sys.executable, "-W", "error", "-m", "conformance.runners.django.article_version_reference"],
                             cwd=root, capture_output=True, check=True, timeout=30)
        self.assertEqual(run.stderr, b"")
        actual = json.loads(run.stdout)
        expected = json.loads((root / "examples/article/apiapp/testdata/path-versions-drf318.json").read_bytes())
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual, expected)
        self.assertEqual(actual["default"], {"version": "v1", "detail": "/api/v1/articles/1/"})
        self.assertEqual([row["status"] for row in actual["unknown"]], [404, 404])
