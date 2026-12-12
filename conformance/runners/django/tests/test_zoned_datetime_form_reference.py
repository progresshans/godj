import json
import unittest

from conformance.runners.django import zoned_datetime_form_reference as reference


class ZonedDateTimeFormReferenceTests(unittest.TestCase):
    def test_active_zone_model_field_matches_locked_observations(self):
        self.assertEqual(reference.observe(), json.loads(reference.EXPECTED.read_text(encoding="utf-8")))
