import json
from pathlib import Path
import tempfile
import unittest

from go_test_events import diagnostics, inspect, InvalidLog, Tail


class GoEventsTests(unittest.TestCase):
    def write(self, *events):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        path = Path(directory.name) / "events.jsonl"
        path.write_text("".join(json.dumps(event) + "\n" for event in events))
        return path

    def test_dependency_build_output_survives_later_success_noise(self):
        path = self.write(
            {"ImportPath": "dependency [build variant]", "Action": "build-output", "Output": "compiler.go:4: undefined: missingSymbol\n"},
            {"ImportPath": "dependency [build variant]", "Action": "build-fail"},
            {"Package": "product", "Action": "fail", "FailedBuild": "dependency [build variant]"},
            {"Package": "unrelated", "Action": "output", "Output": "ok\n" * 100000},
        )
        output, _ = diagnostics(path, 1024)
        self.assertIn("undefined: missingSymbol", output)
        self.assertNotIn("ok\n", output)

    def test_failure_and_timeout_are_visible(self):
        path = self.write(
            {"Package": "p", "Test": "TestFailure", "Action": "output", "Output": "expected rollback\n"},
            {"Package": "p", "Test": "TestFailure", "Action": "fail"},
            {"Package": "p", "Action": "output", "Output": "panic: test timed out after 1m\n"},
            {"Package": "p", "Action": "fail"},
        )
        output, _ = diagnostics(path)
        self.assertIn("expected rollback", output)
        self.assertIn("test timed out", output)

    def test_truncated_or_missing_selected_test_never_passes(self):
        path = self.write({"Package": "p", "Action": "start"}, {"Package": "p", "Test": "TestA", "Action": "run"})
        self.assertTrue(inspect(path).verify())
        path.write_text('{"Action":')
        with self.assertRaises(InvalidLog):
            inspect(path)
        self.assertIn("could not be inspected", diagnostics(path)[0])

    def test_new_test_needs_no_name_inventory_update(self):
        path = self.write(
            {"Package": "p", "Action": "start"},
            *({"Package": "p", "Test": test, "Action": action} for test in ("TestRequired", "TestNewRegression") for action in ("run", "pass")),
            {"Package": "p", "Action": "pass"},
        )
        inventory = inspect(path)
        self.assertEqual([], inventory.verify([("p", "TestRequired")], ["p"], True))
        self.assertTrue(inventory.verify([("p", "TestDeletedRequired")]))

    def test_package_success_cannot_hide_replayed_or_reordered_child_events(self):
        package = {"Package": "p"}
        child = dict(package, Test="TestCollectionRuntime/postgres/native_numeric_domains_and_failures")
        start, end = (dict(package, Action=action) for action in ("start", "pass"))
        run, passed, skipped = (dict(child, Action=action) for action in ("run", "pass", "skip"))
        required = [("p", child["Test"])]
        for name, events in {
            "repeated child start": [start, run, run, passed, end],
            "unexpected skip after pass": [start, run, passed, skipped, end],
            "missing child pass": [start, run, end],
            "pass before run": [start, passed, run, end],
            "replayed terminal": [start, run, passed, passed, end],
            "second run truncated": [start, run, passed, run, end],
            "skip then pass": [start, run, skipped, passed, end],
            "outside package": [start, end, run, passed],
            "missing package": [run, passed],
            "replayed package": [start, run, passed, end, start, end],
        }.items():
            with self.subTest(name=name):
                self.assertTrue(inspect(self.write(*events)).verify(required=required))

    def test_package_skip_contradicts_a_test_run_even_if_other_packages_pass(self):
        required = {"Package": "other", "Test": "TestRequired"}
        for name in ("TestA", "TestA/child"):
            for result in ("pass", "skip"):
                with self.subTest(test=name, result=result):
                    test = {"Package": "p", "Test": name}
                    log = self.write(
                        {"Package": "p", "Action": "start"},
                        dict(test, Action="run"),
                        {"Package": "other", "Action": "start"},
                        dict(required, Action="run"),
                        dict(test, Action=result),
                        dict(required, Action="pass"),
                        {"Package": "other", "Action": "pass"},
                        {"Package": "p", "Action": "skip"},
                    )
                    errors = inspect(log).verify(required=[("other", "TestRequired")])
                    self.assertTrue(errors)

    def test_empty_package_skip_is_valid_only_alongside_real_tests(self):
        start = {"Package": "empty", "Action": "start"}
        skip = {"Package": "empty", "Action": "skip"}
        self.assertTrue(inspect(self.write(start, skip)).verify())
        log = self.write(
            {"Package": "p", "Action": "start"},
            {"Package": "p", "Test": "TestA", "Action": "run"},
            start, skip,
            {"Package": "p", "Test": "TestA", "Action": "pass"},
            {"Package": "p", "Action": "pass"},
        )
        inventory = inspect(log)
        self.assertEqual([], inventory.verify(required=[("p", "TestA")],
                                              packages=["p", "empty"], no_skips=True))
        self.assertTrue(inventory.verify(required=[("empty", "TestA")]))

    def test_interleaved_packages_and_parallel_children_keep_separate_lifetimes(self):
        def events(package, *actions):
            yield {"Package": package, "Action": "start"}
            for action in actions:
                yield {"Package": package, "Test": "TestA/child", "Action": action}

        path = self.write(*events("p", "run", "pause"),
                          *events("q", "run", "pass"), {"Package": "q", "Action": "pass"},
                          {"Package": "p", "Test": "TestA/child", "Action": "cont"},
                          {"Package": "p", "Test": "TestA/child", "Action": "pass"},
                          {"Package": "p", "Action": "pass"})
        self.assertEqual([], inspect(path).verify([("p", "TestA/child"), ("q", "TestA/child")]))

    def test_subtest_skip_and_missing_package_are_rejected(self):
        path = self.write(
            {"Package": "p", "Action": "start"},
            {"Package": "p", "Test": "TestA", "Action": "run"},
            {"Package": "p", "Test": "TestA/sub", "Action": "skip"},
            {"Package": "p", "Test": "TestA", "Action": "pass"},
            {"Package": "p", "Action": "pass"},
        )
        self.assertTrue(inspect(path).verify(no_skips=True))
        self.assertTrue(inspect(path).verify(packages=["missing"]))

    def test_stderr_only_failure_and_secret_redaction(self):
        path = self.write()
        stderr = path.with_suffix('.stderr')
        stderr.write_text("cannot download module\npostgresql://user:private-value@localhost/db\npassword=private-other\n")
        output, _ = diagnostics(path, stderr_path=stderr)
        self.assertIn("cannot download module", output)
        self.assertNotIn("private-value", output)
        self.assertNotIn("private-other", output)

    def test_optional_skip_is_distinct_from_a_required_subtest(self):
        path = self.write(
            {"Package": "p", "Action": "start"},
            *({"Package": "p", "Test": test, "Action": action}
              for test, result in (("TestA", "pass"), ("TestA/sub", "pass"), ("TestOptional", "skip"))
              for action in ("run", result)),
            {"Package": "p", "Action": "pass"},
        )
        inventory = inspect(path)
        self.assertEqual([], inventory.verify(required=[("p", "TestA/sub")]))
        self.assertTrue(inventory.verify(required=[("p", "TestOptional")]))
        self.assertTrue(inventory.verify(no_skips=True))

    def test_oversized_and_wrongly_typed_events_fail_closed(self):
        for event in ({"Action": "output", "Package": []}, {"Action": "output", "Output": "x" * (1 << 20)}):
            path = self.write(event)
            with self.assertRaises(InvalidLog):
                inspect(path)
            output, _ = diagnostics(path, limit=1024)
            self.assertLessEqual(len(output.encode()), 1024)

    def test_large_diagnostic_and_zero_capacity_remain_bounded(self):
        for limit in (0, 1, 1024):
            tail = Tail(limit)
            tail.append("x" * 1000000)
            self.assertLessEqual(len(tail.text().encode()), limit)
            self.assertTrue(tail.truncated)




class ScopedSkipTests(unittest.TestCase):
    write = GoEventsTests.write

    def test_new_owner_rejects_sentinel_package_skips_but_retains_optional_backend_skips(self):
        path = self.write(
            *({'Package': package, 'Action': action} for package in ('checker', 'postgres') for action in ('start',)),
            *({'Package': package, 'Test': test, 'Action': action}
              for package, test, result in (('checker', 'TestRequired', 'pass'), ('checker', 'TestExtra', 'skip'), ('postgres', 'TestLive', 'skip'))
              for action in ('run', result)),
            *({'Package': package, 'Action': 'pass'} for package in ('checker', 'postgres')),
        )
        inventory = inspect(path)
        self.assertTrue(inventory.verify(required=[('checker', 'TestRequired')], no_skip_packages={'checker'}))
        inventory.skips.remove(('checker', 'TestExtra'))
        inventory.passes.add(('checker', 'TestExtra'))
        self.assertEqual([], inventory.verify(required=[('checker', 'TestRequired')], no_skip_packages={'checker'}))


if __name__ == '__main__':
    unittest.main()
