"""The independent app proof must identify the precise instant and the user's zone."""
import unittest

from project_messages import example_cases, verify_rows


class LibraryCalendarEvidenceTests(unittest.TestCase):
    def test_rejects_wrong_clock_zone_and_loss_of_precision(self):
        cases = example_cases()
        rows = [c | {"lang": c["locale"], "header": c["locale"], "status": 200,
                     "added": "Nowa półka" if c["locale"] == "pl" else "New shelf",
                     "due": c["text"], "due-label": c["due_label"]} for c in cases]
        verify_rows(rows, cases)
        zone = next(i for i, row in enumerate(rows) if row["zone"] == "America/New_York")
        row = rows[zone]
        for change in ({"utc": row["html_time"]}, {"html_time": row["utc"]}, {"zone": "UTC"},
                       {"offset": "+00:00"}, {"due": row["utc"]}, {"due-label": ""}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                verify_rows([*rows[:zone], row | change, *rows[zone+1:]], cases)
        with self.assertRaises(ValueError):
            verify_rows([rows[1], *rows[1:]], cases)
