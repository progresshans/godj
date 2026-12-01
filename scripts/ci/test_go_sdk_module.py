import unittest

from go_sdk_module import APP, SDK, VERSION, check_consumer_manifest


class GoSDKConsumptionTests(unittest.TestCase):
    def test_go_resolves_both_direct_require_forms_and_rejects_source_replacements(self):
        main = f"module {APP}\n\ngo 1.26.0\n\n"
        single = f"require {SDK} {VERSION}\n"
        group = f"require (\n {SDK} {VERSION}\n example.com/other v1.0.0\n)\n"
        for declaration in (single, group):
            check_consumer_manifest((main + declaration).encode())
        for invalid in (group.replace(VERSION, "v0.0.1"), single.rstrip() + " // indirect\n",
                        single + f"replace {SDK} => ../sdk\n", "require example.com/other v1.0.0\n"):
            with self.subTest(declaration=invalid), self.assertRaisesRegex(ValueError, "require the versioned SDK"):
                check_consumer_manifest((main + invalid).encode())
