"""Capture-reader controls for the independent data-migration observations."""
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import migration_data_reference as runner


class MigrationDataReferenceTests(unittest.TestCase):
    def setUp(self):
        fingerprint = json.loads((runner.ROOT / "conformance/profiles/django-6.1-sqlite-darwin-arm64.json").read_bytes())["fingerprint"]
        self.report = {
            "authored_rename": json.loads(runner.AUTHORED_RENAME_REFERENCE.read_text()),
            "mixed_state": json.loads(runner.MIXED_STATE_REFERENCE.read_text()),
            "separate_state": json.loads(runner.SEPARATE_STATE_REFERENCE.read_text()),
            "run_sql": json.loads(runner.RUN_SQL_REFERENCE.read_text()),
            "model_rename": json.loads(runner.MODEL_RENAME_REFERENCE.read_text()),
            "model_deletion": json.loads(runner.MODEL_DELETION_REFERENCE.read_text()),
            "backend": "sqlite", "database_version": "3.53.1", "django": "6.1", "python": "3.14.10",
            "observations": json.loads(runner.HISTORICAL_REFERENCE.read_text()), "command_output": dict.fromkeys(("forward", "reverse", "barrier"), {}),
            "input_sha256": runner.input_digests(), "django_commit": fingerprint["django_commit"],
            "upstream_sha256": {"module": "ab" * 32},
            "blank_tightening": json.loads(runner.BLANK_REFERENCE.read_text())["sqlite"],
        }

    def capture(self, directory, report):
        data = json.dumps(report).encode()
        with patch.object(runner.subprocess, "run", return_value=subprocess.CompletedProcess([], 0, stdout=data)):
            return runner.capture({}, directory, "sqlite", "3.53.1")

    def test_native_capture_preserves_raw_bytes_and_rejects_stale_or_missing_evidence(self):
        with tempfile.TemporaryDirectory() as temp:
            directory = Path(temp)
            observed, receipt = self.capture(directory, self.report)
            self.assertEqual(observed, self.report)
            data = (directory / receipt["file"]).read_bytes()
            self.assertEqual(data, json.dumps(self.report).encode())
            self.assertEqual(receipt["sha256"], hashlib.sha256(data).hexdigest())
            for field, replacement in (
                ("backend", "postgresql"), ("database_version", "3.48.0"), ("django_commit", "other"),
                ("input_sha256", {"migration_data_reference.py": "ff" * 32}),
                ("observations", self.report["observations"] | {"reversed": {}}),
                ("observations", {k: v for k, v in self.report["observations"].items() if k != "first_reverse"}),
                ("model_deletion", self.report["model_deletion"] | {"restored": self.report["model_deletion"]["before"]}),
                ("command_output", {"forward": {}, "reverse": {}}),
                ("model_rename", {"fixed_table": self.report["model_rename"]["derived_table"]}),
                ("run_sql", self.report["run_sql"] | {"rolled_back": []}),
                ("separate_state", self.report["separate_state"] | {"following": self.report["separate_state"]["before"]}),
                ("mixed_state", self.report["mixed_state"] | {"reverse_rollback": self.report["mixed_state"]["before"]}),
                ("authored_rename", self.report["authored_rename"] | {"derived_table": self.report["authored_rename"]["fixed_table"]}),
                ("authored_rename", self.report["authored_rename"] | {"state_only": self.report["authored_rename"]["fixed_table"]}),
                ("blank_tightening", json.loads(runner.BLANK_REFERENCE.read_text())["postgresql"]),
            ):
                with self.subTest(field=field), self.assertRaises(ValueError):
                    self.capture(directory, self.report | {field: replacement})
                self.assertEqual((directory / receipt["file"]).read_bytes(), data)

    def test_backends_compare_observed_types_and_sources(self):
        runner.compare(self.report, self.report | {"backend": "postgresql"})
        other = copy.deepcopy(self.report)
        other["observations"]["first_reverse"] = {"rows": True}
        with self.assertRaisesRegex(ValueError, "observations"):
            runner.compare(self.report, other)
        with self.assertRaisesRegex(ValueError, "upstream_sha256"):
            runner.compare(self.report, self.report | {"upstream_sha256": {}})
        other = copy.deepcopy(self.report)
        other["model_rename"]["derived_table"]["reversed"] = other["model_rename"]["derived_table"]["renamed"]
        with self.assertRaisesRegex(ValueError, "model_rename"):
            runner.compare(self.report, other)
        other = copy.deepcopy(self.report)
        other["authored_rename"]["state_only"]["reversed"]["peer_fk"] = False
        with self.assertRaisesRegex(ValueError, "authored_rename"):
            runner.compare(self.report, other)
