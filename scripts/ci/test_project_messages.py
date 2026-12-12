"""The independent app proof must identify the precise instant and the user's zone."""
import unittest

from project_messages import example_cases, validation_cases, verify_rows, verify_validation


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

    def test_validation_requires_each_language_submission_and_correction(self):
        cases = validation_cases()
        rows = []
        for case in cases:
            tag, code = case["locale"], case.get("code")
            lang = {"fr-ca": "fr-CA" if code == "invalid" else "fr"}.get(tag, tag)
            if tag == "es" and code == "required":
                lang = "en"
            rows.append(dict(locale=tag, input=case["input"], count=case.get("count"), lang=tag, header=tag,
                             status=400 if code else 200, errors=[dict(code=code, text=case["message"], language=lang)] if code else [],
                             invalid="true" if code else None, describedby="count-errors" if code else None,
                             error_target=bool(code), input_zone="Asia/Seoul"))
        verify_validation(rows, cases)
        for change in ({"errors": []}, {"status": 200}, {"describedby": None}, {"input": "changed"},
                       {"errors": [rows[0]["errors"][0] | {"language":"fr"}]}, {"count":"1"}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                verify_validation([rows[0] | change, *rows[1:]], cases)
        with self.assertRaises(ValueError):
            verify_validation([rows[1], *rows[1:]], cases)
