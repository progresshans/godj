import json
import platform
import subprocess
import sys
import unittest
from pathlib import Path


class ArticleThrottleTests(unittest.TestCase):
    def test_authenticated_write_window(self):
        root = Path(__file__).resolve().parents[4]
        result = subprocess.run([sys.executable, "-W", "error", "-m", "conformance.runners.django.article_throttle_reference"],
                                cwd=root, check=True, capture_output=True, timeout=30)
        self.assertEqual(result.stderr, b"")
        actual = json.loads(result.stdout)
        expected = json.loads((root / "examples/article/apiapp/testdata/creation-throttle-drf318.json").read_bytes())
        self.assertEqual(actual.pop("python"), platform.python_version())
        self.assertEqual(expected.pop("python"), "3.14.10")
        self.assertEqual(actual, expected)
        self.assertEqual([row["status"] for row in actual["cases"]], [403, 201, 201, 429, 201, 429, 201, 429, 400, 429])
