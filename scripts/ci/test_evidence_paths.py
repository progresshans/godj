"""Exercise the docs gate with a disposable checkout, not developer files."""
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


class EvidencePathsTest(unittest.TestCase):
    def test_machine_paths_are_not_durable_evidence_even_in_inline_code(self):
        checker = Path(__file__).resolve().parents[1] / "check_docs.py"
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            subprocess.run(["git", "init", "-q", directory], check=True)
            (root / "scripts").mkdir()
            local = root / "scripts" / checker.name
            shutil.copyfile(checker, local)
            evidence = root / "docs/status/TEST_EVIDENCE.md"
            evidence.parent.mkdir(parents=True)
            evidence.write_text("[source](../../scripts/check_docs.py) · [CI](https://example.org/users/run)\n")
            subprocess.run([sys.executable, local], cwd=root, capture_output=True, check=True)

            for value in ("~/Documents/runs/out.log", "/Users/person/work/receipt.json",
                          "/private/var/folders/ab/test/T/run", "godj-verification/run/proof.json"):
                with self.subTest(path=value):
                    evidence.write_text(f"# Results\n\nlocal receipt: `{value}`\n")
                    run = subprocess.run([sys.executable, local], cwd=root, text=True, capture_output=True)
                    self.assertNotEqual(run.returncode, 0)
                    self.assertIn("TEST_EVIDENCE.md:3:", run.stderr)
