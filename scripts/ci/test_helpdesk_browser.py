import base64
import hashlib
import io
import json
from pathlib import Path
import tarfile
import tempfile
import unittest
from urllib.parse import urlencode

from helpdesk_browser import SERVICE_PREVIEW_CHECKS, verify_service_preview, expected_service_values, DEADLINE_CALENDAR_CHECKS, verify_deadline_calendar, DEADLINE_PREVIEW_CHECKS, verify_deadline_preview, COST_PREVIEW_CHECKS, verify_cost_preview, LABEL_USAGE_CHECKS, verify_label_usage, REPORT_STATUS_CHECKS, SUMMARY_CHECKS, result_document, verify_committed, verify_report_status, verify_summary
from helpdesk_browser import BROWSER_PERMISSIONS, verify_selected_account, verify_ticket_editor
from helpdesk_browser import SCHEDULE_CALLS, SCHEDULE_VALUES, ticket_requests
from helpdesk_browser import FIXTURE, ROOT, TYPESCRIPT_CHECKS, TYPESCRIPT_OPERATIONS, TYPESCRIPT_WIRE_CHECKS, TYPESCRIPT_WRITE_CHECKS, verify_client_writes, verify_typescript


def selected_account():
    return {'model': 'godj_identity.user', 'domain': 'a' * 64, 'role_fingerprint': 'b' * 64,
            'actor_id': 'user-' + 'c' * 64, 'active': True, 'staff': True, 'superuser': False,
            'permissions': list(BROWSER_PERMISSIONS), 'session_records': 1}


class BrowserEvidenceTest(unittest.TestCase):
    def test_localized_inputs_require_reopened_canonical_values(self):
        from helpdesk_browser import verify_localized_form
        clock = "15:04:05.123456"
        wire = ["1234.50", "2026-12-11", clock, "2026-12-11T15:04:05.123456Z"]
        browser = {
            "chrome": [["fr", "Administration", "Déconnexion", "Enregistrer"], ["en", "Administration", "Log out", "Save"]],
            "validation": [
                [["expected_cost", "invalid", "Saisissez un nombre.", "fr", True], ["service_on", "invalid", "Saisissez une date valide.", "fr", True]],
                [["expected_cost", "invalid", "Enter a number.", "en", True], ["service_on", "invalid", "Enter a valid date.", "en", True]],
            ],
            "englishRejected": ["many", "2026-02-31"],
            "rowValidation": [["tickets-0-service_on", "invalid", "Saisissez une date valide.", "fr", True]],
            "rowInput": "31/02/2026",
            "languages": ["fr", "en"], "errors": [["expected_cost", "invalid"], ["service_on", "invalid"]],
            "rejected": ["1\u202f234,50", "31/02/2026"],
            "french": ["1\u00a0234,50", "11/12/2026", clock, "11/12/2026 " + clock],
            "english": ["1,234.50", "2026-12-11", clock, "2026-12-11 " + clock],
            "read": [
                [["fr", "11 décembre 2026", wire[1], wire[1], "", ""], ["fr", "15:04", "15:04:05.123", clock, "", ""],
                 ["fr", "11 décembre 2026 15:04", "2026-12-11T15:04:05.123Z", wire[3], "UTC", "+00:00"]],
                [["en", "Dec. 11, 2026", wire[1], wire[1], "", ""], ["en", "3:04 p.m.", "15:04:05.123", clock, "", ""],
                 ["en", "Dec. 11, 2026, 3:04 p.m.", "2026-12-11T15:04:05.123Z", wire[3], "UTC", "+00:00"]],
            ],
            "formset": ["1\u00a0234,50", "11/12/2026", "1"], "wire": wire,
        }
        self.assertEqual(verify_localized_form(browser, {"localized_form": wire}), browser)
        for change in ({"chrome": []}, {"validation": list(reversed(browser["validation"]))}, {"rowValidation": []}, {"rowInput": ""}, {"read": []}, {"read": list(reversed(browser["read"]))}, {"errors": []}, {"wire": browser["french"]}, {"formset": []}, {"english": browser["french"]}):
            with self.assertRaises(ValueError):
                verify_localized_form(browser | change, {"localized_form": wire})
        with self.assertRaises(ValueError):
            verify_localized_form(browser, {"localized_form": ["123450", *wire[1:]]})

    def test_ticket_editor_keeps_decimal_row_identities_and_checks_the_redisplayed_form(self):
        keys = [2**53, 2**53 + 1, 2**63 - 2, 2**63 - 1]
        committed = {'committed_tickets': [{'id': key} for key in keys]}
        ids = [str(key) for key in keys[:3]]
        result = {'initial': 3, 'total': 5, 'row_ids': ids, 'error_row_id': ids[0],
                  'groups': [f'Ticket {n} of 5' for n in range(1, 6)], 'error_field': 'external_reference',
                  'error_code': 'invalid', 'post_status': 200, 'input_retained': True,
                  'fallback_message': 'Check this value.', 'specific_message': 'Enter a value.', 'required_status': 200}
        verify_ticket_editor(result, committed)
        for change in ({'row_ids': [ids[0], ids[0], ids[2]]}, {'row_ids': keys[:3]}, {'error_row_id': keys[0]},
                       {'initial': False}, {'total': 6}, {'groups': result['groups'][:-1]}, {'error_field': 'subject'},
                       {'error_code': 'required'}, {'post_status': 303}, {'input_retained': False},
                       {'fallback_message': ''}, {'specific_message': 'Check this value.'}, {'required_status': '200'}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                verify_ticket_editor(result | change, committed)

    def test_typescript_evidence_binds_browser_checks_to_the_installed_files(self):
        cases = sorted(TYPESCRIPT_CHECKS)
        wire = sorted(TYPESCRIPT_WIRE_CHECKS)
        files = ['README.md', 'dist/client.d.ts', 'dist/client.js', 'package.json']
        with tempfile.TemporaryDirectory() as directory:
            assets = Path(directory)
            (assets / 'openapi.json').write_text('{}')
            (assets / 'consumer.js').write_text('application')
            package = {'name': '@godj-example/helpdesk-client', 'version': '0.0.0', 'files': files,
                       'operations': sorted(TYPESCRIPT_OPERATIONS), 'wire_checks': wire}
            with tarfile.open(assets / 'client.tgz', 'w:gz') as archive:
                for name in files:
                    data = ((ROOT / 'examples/helpdesk/browser-client' / name).read_bytes()
                            if name in ('README.md', 'package.json') else name.encode())
                    member = tarfile.TarInfo('package/' + name)
                    member.size = len(data)
                    archive.addfile(member, io.BytesIO(data))
            for key, path in {
                'operations_sha256': ROOT / 'examples/helpdesk/browser-client/operations.json',
                'schema_sha256': assets / 'openapi.json', 'bundle_sha256': assets / 'consumer.js',
                'package_sha256': assets / 'client.tgz', 'source_sha256': ROOT / 'examples/helpdesk/browser-client/src/client.ts',
                'consumer_sha256': FIXTURE / 'typescript_consumer.ts', 'types_sha256': FIXTURE / 'typescript_types.ts',
                'wire_sha256': FIXTURE / 'typescript_wire.mjs',
            }.items():
                package[key] = hashlib.sha256(path.read_bytes()).hexdigest()
            package['module_sha256'] = hashlib.sha256(b'dist/client.js').hexdigest()
            package['declarations_sha256'] = hashlib.sha256(b'dist/client.d.ts').hexdigest()
            requests = [['GET', '/api/tickets/' + path + '/?' + urlencode(query), status] for path, query, status in SCHEDULE_CALLS]
            observation = {'cases': cases, 'schedules': SCHEDULE_VALUES, 'schedule_requests': requests}
            result = verify_typescript(observation, package, assets)
            self.assertEqual(result['cases'], cases)
            for bad in (cases[:-1], [cases[0]] * len(cases), [*cases[:-1], {}]):
                with self.subTest(cases=bad), self.assertRaises(ValueError):
                    verify_typescript(observation | {'cases': bad}, package, assets)
            for change in ({'wire_checks': wire[:-1]}, {'wire_checks': [wire[0]] * len(wire)},
                           {'operations': package['operations'][:1]}, {'source_sha256': ''}, {'wire_sha256': ''},
                           {'bundle_sha256': ''}, {'module_sha256': ''}, {'declarations_sha256': ''}):
                with self.subTest(change=change), self.assertRaises(ValueError):
                    verify_typescript(observation, package | change, assets)
            for change in ({'schedules': SCHEDULE_VALUES | {'filtered': None}}, {'schedule_requests': requests[:-1]},
                           {'schedule_requests': [requests[0], *requests]},
                           {'schedule_requests': [['GET', requests[0][1].replace('%2B', '+'), 200], *requests[1:]]},
                           {'schedule_requests': [*requests[:-1], ['GET', requests[-1][1], 200]]}):
                with self.subTest(change=change), self.assertRaises(ValueError):
                    verify_typescript(observation | change, package, assets)

    def test_browser_writes_require_exact_persisted_rows_and_actor_audit(self):
        account = selected_account()
        cases = sorted(TYPESCRIPT_WRITE_CHECKS)
        result = {'cases': cases, 'deleted_id': '3', 'retained_id': '4'}
        event = {'domain': account['domain'], 'actor_id': account['actor_id'], 'model': 'helpdesk.label',
                 'action': 'add', 'object_id': 4, 'sequence': 7, 'changed_fields': []}
        rows = [{'id': 1, 'category': 1, 'name': 'Desk & <one>', 'audit': []},
                {'id': 2, 'category': 1, 'name': 'Spare __prefix__', 'audit': []},
                {'id': 4, 'category': 1, 'name': 'SDK retained', 'audit': [event]}]
        native = {'selected_account': account, 'labels': rows, 'label_audit_count': 1, 'ticket_count': 1, 'link_count': 0}
        text = '{"amount":9007199254740993,"decimal":1.2300,"nested":[null,"text"],"scientific":1e+80}'
        digest = base64.b64encode(hashlib.sha256(text.encode()).digest()).decode()
        reference = 'ec3f1530-c1ce-4e26-a0b0-4e4a24e37b20'
        native['ticket'] = {'id': 1, 'subject': 'Existing browser ticket', 'priority': 1, 'reference': reference, 'json': text, 'base64': digest}
        result['tickets'] = {'id': '1', 'created': '2', 'bulk': ['3', '4'], 'remaining': ['1'], 'created_json': text,
                             'retained_json': text, 'updated_json': '[-0,1.00e-4]', 'uuid': reference, 'created_base64': digest,
                             'base64': digest, 'priorities': [['4', '1'], ['3', '0']], 'rejected_fields': [['external_reference', 'unique', '1']]}
        result['ticket_requests'] = ticket_requests('1', '2', '3', '4')
        self.assertEqual(verify_client_writes(result, native), result)
        for change in ({'ticket_requests': result['ticket_requests'][:-1]}, {'tickets': result['tickets'] | {'bulk': ['2', '4']}},
                       {'tickets': result['tickets'] | {'retained_json': text.replace('1.2300', '1.23')}}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                verify_client_writes(result | change, native)
        for change in ({'base64': 'AAAA'}, {'priority': True}, {'id': True}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                verify_client_writes(result, native | {'ticket': native['ticket'] | change})
        for change in ({'cases': cases[:-1]}, {'deleted_id': '4'}, {'retained_id': '5'}, {'deleted_id': True}):
            with self.subTest(result=change), self.assertRaises(ValueError):
                verify_client_writes(result | change, native)
        for change in ({'label_audit_count': 2}, {'label_audit_count': True}, {'labels': rows[:-1]},
                       {'labels': rows + [dict(rows[-1], id=3)]}, {'link_count': 1},
                       {'labels': rows[:-1] + [dict(rows[-1], audit=[dict(event, actor_id='unrelated')])]}):
            with self.subTest(native=change), self.assertRaises(ValueError):
                verify_client_writes(result, native | change)

    def test_native_account_proof_rejects_legacy_unbound_or_superuser_substitutes(self):
        valid = selected_account()
        verify_selected_account({'selected_account': valid})
        for missing in valid:
            with self.subTest(missing=missing), self.assertRaises(ValueError):
                verify_selected_account({'selected_account': {key: value for key, value in valid.items() if key != missing}})
        for bad in (None, {}, dict(valid, model='other.user'), dict(valid, domain=''), dict(valid, domain='0' * 64),
                    dict(valid, role_fingerprint='A' * 64), dict(valid, actor_id='browser-operator'),
                    dict(valid, active=False), dict(valid, staff=False), dict(valid, superuser=True),
                    dict(valid, session_records=0), dict(valid, session_records=True), dict(valid, session_records=257),
                    dict(valid, permissions=['foreign.permission'] * len(BROWSER_PERMISSIONS)),
                    dict(valid, permissions=list(BROWSER_PERMISSIONS[:-1])),
                    dict(valid, permissions=list(BROWSER_PERMISSIONS) + ['foreign.permission']),
                    dict(valid, credential='must not be evidence')):
            with self.subTest(value=bad), self.assertRaises(ValueError):
                verify_selected_account({'selected_account': bad})
        with self.assertRaises(ValueError):
            verify_selected_account({})

    def test_cli_process_success_cannot_hide_a_tool_error_or_missing_result(self):
        count = len(SUMMARY_CHECKS)
        result = {'passed': count, 'cases': list(SUMMARY_CHECKS)}
        output = '### Result\n' + json.dumps(result) + '\n### Ran Playwright code\nprobe();\n'
        self.assertEqual(verify_summary(result_document(output)), result)
        for bad in ('', '### Error\ntimeout\n', output + '### Error\nlate failure\n',
                    output + output, '### Result\nnull\n', '### Result\n{}\ntruncated result'):
            with self.subTest(output=bad), self.assertRaises(ValueError):
                result_document(bad)
        for bad in ({}, dict(result, passed=count - 1), dict(result, passed=float(count)),
                    dict(result, cases=result['cases'][:-1]), dict(result, cases=['same'] * count), dict(result,cases=['foreign-'+str(i) for i in range(count)])):
            with self.subTest(result=bad), self.assertRaises(ValueError):
                verify_summary(bad)

    def test_stored_result_requires_full_read_only_proof_and_no_audit(self):
        result = {'selected_account': selected_account(), 'service_preview_read_only_unchanged': True, 'deadline_calendar_read_only_unchanged': True, 'deadline_preview_read_only_unchanged': True, 'cost_preview_read_only_unchanged': True, 'summary_read_only_unchanged': True, 'initial_summary_tickets': 30,
                  'committed_tickets': [{**expected_service_values(i + 1), 'id': i + 1, 'audit': [], 'expected_cost': {2: '0.1', 3: '0.2'}.get(i + 1),
                                         'due_at': {2: '2024-02-28T23:59:59.999999Z', 3: '2024-02-29T00:00:00.000001Z'}.get(i + 1)} for i in range(30)],
                  'committed_links': [{'ID': index + 1, 'TicketID': ticket, 'LabelID': label}
                                      for index, (ticket, label) in enumerate([(1, 1), (2, 1), (3, 1)] + [(1, label) for label in range(3, 27)])],
                  'label_usage_read_only_unchanged': True, 'initial_usage_labels': 26, 'initial_usage_links': 27,
                  'committed_labels': [{'id': i + 1, 'category': 2 if i == 25 else 1, 'audit': []} for i in range(26)],
                  'report_status_read_only_unchanged': True, 'initial_status_reports': 30,
                  'committed_reports': [{'id': i + 1, 'ticket': i + 1, 'audit': []} for i in range(30)]}
        verify_committed(result)
        service_bad = [dict(result, service_preview_read_only_unchanged=False),
                       {key: value for key, value in result.items() if key != 'service_preview_read_only_unchanged'}]
        for field in ('service_on', 'service_at', 'elapsed'):
            service_bad.append(dict(result, committed_tickets=[{key: value for key, value in row.items() if key != field} for row in result['committed_tickets']]))
            for replacement in (None, 'wrong'):
                service_bad.append(dict(result, committed_tickets=[dict(row, **{field: replacement}) for row in result['committed_tickets']]))
        for bad in service_bad:
            with self.subTest(result=bad), self.assertRaises(ValueError):
                verify_committed(bad)
        for bad in ({}, dict(result, cost_preview_read_only_unchanged=False),
                    {key: value for key, value in result.items() if key != 'deadline_calendar_read_only_unchanged'},
                    dict(result, deadline_calendar_read_only_unchanged=False),
                    {key: value for key, value in result.items() if key != 'deadline_preview_read_only_unchanged'},
                    dict(result, deadline_preview_read_only_unchanged=False),
                    dict(result, committed_tickets=[{key: value for key, value in row.items() if key != 'due_at'} for row in result['committed_tickets']]),
                    dict(result, committed_tickets=[dict(row, due_at=None) for row in result['committed_tickets']]),
                    dict(result, committed_tickets=[dict(row, due_at='2024-02-29T00:00:00.000002Z') if row['id'] == 3 else row for row in result['committed_tickets']]),
                    dict(result, committed_tickets=[dict(row, due_at='2024-02-29T09:00:00.000001+09:00') if row['id'] == 3 else row for row in result['committed_tickets']]),
                    dict(result, committed_tickets=[dict(row, due_at='2024-02-29T00:00:00.000001Z') if row['id'] == 1 else row for row in result['committed_tickets']]),
                    dict(result, committed_tickets=[dict(row, expected_cost='0') for row in result['committed_tickets']]),
                    dict(result, summary_read_only_unchanged=False),
                    dict(result, initial_summary_tickets=29),
                    dict(result, committed_tickets=result['committed_tickets'][:-1]),
                    dict(result, committed_links=[{'ticket': 1, 'label': 1}]),
                    dict(result, committed_tickets=[{'id': 1, 'audit': []}] * 30),
                    dict(result, committed_tickets=[{'id': i + 1, 'audit': ['change']} for i in range(30)]),
                    dict(result, label_usage_read_only_unchanged=False),
                    dict(result, initial_usage_labels=25), dict(result, initial_usage_links=26),
                    dict(result, committed_labels=result['committed_labels'][:-1]),
                    dict(result, committed_labels=[dict(row, audit=['change']) for row in result['committed_labels']]),
                    dict(result, committed_links=result['committed_links'][:-1]),
                    dict(result, committed_links=[dict(row, LabelID=2) for row in result['committed_links']]),
                    dict(result, report_status_read_only_unchanged=False),
                    dict(result, initial_status_reports=29), dict(result, committed_reports=result['committed_reports'][:-1]),
                    dict(result, committed_reports=[{'id': i + 1, 'ticket': i + 2, 'audit': []} for i in range(30)]),
                    dict(result, committed_reports=[{'id': i + 1, 'ticket': i + 1, 'audit': ['change']} for i in range(30)])):
            with self.subTest(result=bad), self.assertRaises(ValueError):
                verify_committed(bad)

    def test_report_status_requires_the_exact_checklist(self):
        result = {'passed': len(REPORT_STATUS_CHECKS), 'cases': list(REPORT_STATUS_CHECKS)}
        self.assertEqual(verify_report_status(result), result)
        for bad in ({}, dict(result, passed=True), dict(result, passed=result['passed'] - 1),
                    dict(result, cases=result['cases'][:-1]),
                    dict(result, cases=[result['cases'][0]] * result['passed']),
                    dict(result, cases=['foreign-' + str(i) for i in range(result['passed'])])):
            with self.subTest(result=bad), self.assertRaises(ValueError):
                verify_report_status(bad)

    def test_label_usage_requires_the_exact_checklist(self):
        result = {'passed': len(LABEL_USAGE_CHECKS), 'cases': list(LABEL_USAGE_CHECKS)}
        self.assertEqual(verify_label_usage(result), result)
        for bad in ({}, dict(result, passed=True), dict(result, passed=result['passed'] - 1),
                    dict(result, cases=result['cases'][:-1]),
                    dict(result, cases=[result['cases'][0]] * result['passed']),
                    dict(result, cases=['foreign-' + str(i) for i in range(result['passed'])])):
            with self.subTest(result=bad), self.assertRaises(ValueError):
                verify_label_usage(bad)


    def test_cost_preview_requires_every_browser_check(self):
        result = {'passed': len(COST_PREVIEW_CHECKS), 'cases': list(COST_PREVIEW_CHECKS)}
        self.assertEqual(verify_cost_preview(result), result)
        for bad in ({}, dict(result, passed=True), dict(result, passed=result['passed'] - 1),
                    dict(result, cases=result['cases'][:-1]),
                    dict(result, cases=[result['cases'][0]] * result['passed']),
                    dict(result, cases=['foreign-' + str(i) for i in range(result['passed'])])):
            with self.subTest(result=bad), self.assertRaises(ValueError):
                verify_cost_preview(bad)

    def test_deadline_preview_requires_every_check_once(self):
        result = {'passed': len(DEADLINE_PREVIEW_CHECKS), 'cases': list(DEADLINE_PREVIEW_CHECKS)}
        self.assertEqual(verify_deadline_preview(result), result)
        for bad in ({}, dict(result, passed=True), dict(result, passed=float(result['passed'])),
                    dict(result, passed=result['passed'] - 1), dict(result, cases=result['cases'][:-1]),
                    dict(result, cases=result['cases'] + [result['cases'][0]]),
                    dict(result, cases=[result['cases'][0]] * result['passed']),
                    dict(result, cases=['foreign-' + str(i) for i in range(result['passed'])]),
                    dict(result, cases=[None] + result['cases'][1:])):
            with self.subTest(result=bad), self.assertRaises(ValueError):
                verify_deadline_preview(bad)


    def test_deadline_calendar_requires_every_check_once(self):
        result = {'passed': len(DEADLINE_CALENDAR_CHECKS), 'cases': list(DEADLINE_CALENDAR_CHECKS)}
        self.assertEqual(verify_deadline_calendar(result), result)
        for bad in ({}, dict(result, passed=True), dict(result, passed=float(result['passed'])),
                    dict(result, passed=result['passed'] - 1), dict(result, cases=result['cases'][:-1]),
                    dict(result, cases=result['cases'] + [result['cases'][0]]),
                    dict(result, cases=[result['cases'][0]] * result['passed']),
                    dict(result, cases=['foreign-' + str(i) for i in range(result['passed'])]),
                    dict(result, cases=[None] + result['cases'][1:])):
            with self.subTest(result=bad), self.assertRaises(ValueError):
                verify_deadline_calendar(bad)
        # Every period/form/error assertion is mandatory, including when the
        # old daily-only receipt still has a plausible positive count.
        for missing in DEADLINE_CALENDAR_CHECKS:
            cases = [name for name in DEADLINE_CALENDAR_CHECKS if name != missing]
            with self.subTest(missing=missing), self.assertRaises(ValueError):
                verify_deadline_calendar({'passed': len(cases), 'cases': cases})



    def test_service_preview_requires_every_check_once(self):
        result = {'passed': len(SERVICE_PREVIEW_CHECKS), 'cases': list(SERVICE_PREVIEW_CHECKS)}
        self.assertEqual(verify_service_preview(result), result)
        for bad in ({}, dict(result, passed=True), dict(result, passed=float(result['passed'])),
                    dict(result, passed=result['passed'] - 1), dict(result, cases=result['cases'][:-1]),
                    dict(result, cases=result['cases'] + [result['cases'][0]]),
                    dict(result, cases=[result['cases'][0]] * result['passed']),
                    dict(result, cases=['foreign-' + str(i) for i in range(result['passed'])]),
                    dict(result, cases=[None] + result['cases'][1:])):
            with self.subTest(result=bad), self.assertRaises(ValueError):
                verify_service_preview(bad)
        for missing in SERVICE_PREVIEW_CHECKS:
            cases = [name for name in SERVICE_PREVIEW_CHECKS if name != missing]
            with self.subTest(missing=missing), self.assertRaises(ValueError):
                verify_service_preview({'passed': len(cases), 'cases': cases})


if __name__ == '__main__':
    unittest.main()
