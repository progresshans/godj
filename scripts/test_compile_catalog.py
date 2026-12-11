"""Exercise publication using the same GNU msgfmt binary as the developer."""
import gettext
import io
from pathlib import Path
import subprocess
import tempfile
import unittest

from scripts.compile_catalog import compile_catalog


class CompileCatalogTests(unittest.TestCase):
    def test_check_and_failed_update_preserve_the_published_catalog(self):
        source = Path(__file__).resolve().parents[1] / "identity/account/locale/ko/LC_MESSAGES/account.po"
        with tempfile.TemporaryDirectory() as temp:
            po = Path(temp) / "account messages.po"
            mo = po.with_suffix(".mo")
            po.write_bytes(source.read_bytes())
            with self.assertRaises(ValueError):
                compile_catalog(po, check=True)
            self.assertFalse(mo.exists())
            compile_catalog(po)
            self.assertEqual(mo.read_bytes(), source.with_suffix(".mo").read_bytes())
            po.write_text(po.read_text(encoding="utf-8").replace('msgstr "로그인"', 'msgstr "접속"'), encoding="utf-8")
            with self.assertRaises(ValueError):
                compile_catalog(po, check=True)
            self.assertEqual(mo.read_bytes(), source.with_suffix(".mo").read_bytes())
            compile_catalog(po)
            updated = mo.read_bytes()
            self.assertEqual(gettext.GNUTranslations(io.BytesIO(updated)).gettext("Sign in"), "접속")
            po.write_bytes(b'not a PO file\n')
            with self.assertRaises(subprocess.CalledProcessError):
                compile_catalog(po)
            self.assertEqual(mo.read_bytes(), updated)
