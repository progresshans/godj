"""Exercise the docs gate with a disposable checkout, not developer files."""
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


class EvidencePathsTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = root = Path(directory.name)
        self.env = {key: value for key, value in os.environ.items() if not key.startswith("GIT_")}
        subprocess.run(["git", "init", "-q", root], env=self.env, check=True)
        (root / "scripts").mkdir()
        checker = Path(__file__).resolve().parents[1] / "check_docs.py"
        self.local = root / "scripts" / checker.name
        shutil.copyfile(checker, self.local)
        self.evidence = root / "docs/status/TEST_EVIDENCE.md"
        self.evidence.parent.mkdir(parents=True)

    def check(self, body):
        self.evidence.write_text("# Results\n\n" + body + "\n")
        return subprocess.run([sys.executable, self.local], cwd=self.root, env=self.env,
                              text=True, capture_output=True)

    def test_machine_paths_are_not_durable_evidence_even_in_inline_code(self):
        for path in ("~/Documents/runs/out.log", "/Users/person/work/receipt.json",
                     "/home/person/work/run.log", "/private/var/folders/ab/test/T/run",
                     r"D:\Users\person name\run.log", "c:/users/person/test",
                     "godj-verification/run/proof.json", r"/home/person/My\ Files/run",
                     "%2Fhome%2Fperson%2Frun", "file:///var/log/proof", "FiLe:/home/person/output"):
            with self.subTest(path=path):
                result = self.check(f"local receipt: `{path}`")
                self.assertNotEqual(result.returncode, 0)
                self.assertIn("TEST_EVIDENCE.md:3: reference a repository file", result.stderr)

    def test_fences_links_and_original_line_numbers(self):
        result = self.check("```sh\ncat /tmp/receipt\n```\n[proof](file:///Users/a/My%20Files/result)"
                            "\n~~~\n/home/user/run\n~~~")
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual([line.split(":")[1] for line in result.stderr.splitlines()], ["4", "6", "8"])

    def test_public_urls_variables_and_other_documents_are_allowed(self):
        (self.root / "README.md").write_text("`/tmp/example`\n")
        result = self.check("[source](../../scripts/check_docs.py) · [CI](https://example.org/home/user/run)\n"
                            "https://host.example/Users/joe/ https://example.org/~/article\n"
                            "```sh\ncat $TMPDIR/run\nroot=$(mktemp -d)\n```")
        self.assertEqual(result.returncode, 0, result.stderr)
        result = self.check("[source](../../missing.md)\n```\n[example](unused)\n```")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing ../../missing.md", result.stderr)
        self.assertNotIn("unused", result.stderr)
