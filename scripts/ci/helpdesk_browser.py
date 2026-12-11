#!/usr/bin/env python3
"""Run the pinned CLI against a disposable Helpdesk and preserve full evidence.

The normal integration owner prepares node-tools with npm ci and installs its
matching Chromium. This runner never uses a deployment or existing browser.
"""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
from browser_client_package import verify_package
from helpdesk_explorer import verify_read as verify_explorer_read, verify_writes as verify_explorer_writes
import tempfile
import time
from urllib.parse import parse_qsl, urlsplit

ROOT = Path(__file__).resolve().parents[2]
VALIDATION_REFERENCE = ROOT / "forms/testdata/validation-messages-django61.json"
FIXTURE = ROOT / 'examples/helpdesk/testdata/browser'
TYPESCRIPT_CHECKS = {
    'session response headers', 'optional next label page', 'exact decimal and floating metric',
    'external client follows the published page', 'required null and absent metadata',
    'both signed int64 boundaries over HTTP', 'typed invalid query response', 'anonymous typed denial',
}
TYPESCRIPT_WIRE_CHECKS = {
    'lossless signed endpoints and omitted member', 'rejects invalid types ranges duplicates and non-JSON',
    'canonical decimals durations and Unicode scalar strings',
    'declared error status and representation', 'streams bounded UTF-8 before publishing a result',
    'invalid query and pre-cancelled calls make no request',
    'writes use exact path segments JSON CSRF and bodyless responses',
    'invalid write input and byte budgets stop before transport',
    'calendar dates and UTC instants retain exact Gregorian days and six digits',
    'service clocks distinguish midnight microseconds and null',
    'JSON field retains numeric tokens and validates Unicode duplicate names and model budgets',
    'ticket reads preserve legacy int64 UUID raw JSON and canonical base64',
    'ticket writes enforce bigint choices and distinguish omission null and validated JSON',
}
TYPESCRIPT_WRITE_CHECKS = {
    'server refuses an invalid write token', 'server returns typed field validation',
    'create normalizes the name and assigns the category', 'detail reads the created row',
    'ensure reuses the existing scoped label', 'PATCH preserves an omitted name', 'PUT updates the same row',
    'ensure returns the newly committed label', 'DELETE returns no content and a fresh detail returns not found',
    'filtered list contains only the retained label',
}
TYPESCRIPT_OPERATIONS = {
    'helpdesk:label-usage', 'helpdesk:ticket-summary', 'helpdesk:label-list', 'helpdesk:label-detail',
    'helpdesk:label-create', 'helpdesk:label-ensure', 'helpdesk:label-patch', 'helpdesk:label-update', 'helpdesk:label-delete',
    'helpdesk:deadline-calendar', 'helpdesk:deadline-preview', 'helpdesk:service-preview',
    'helpdesk:ticket-list', 'helpdesk:ticket-detail', 'helpdesk:ticket-create', 'helpdesk:ticket-update',
    'helpdesk:ticket-patch', 'helpdesk:ticket-delete', 'helpdesk:ticket-bulk-create', 'helpdesk:ticket-bulk-update',
    'helpdesk:ticket-raise-priority',
}
SCHEDULE_AS_OF = '2024-02-29T09:00:00.000001999+09:00'
SCHEDULE_SHIFT = '00:00:00.000001'
SCHEDULE_CALLS = (
    ('deadline-preview', {'as_of': SCHEDULE_AS_OF, 'shift': SCHEDULE_SHIFT}, 200),
    ('deadline-calendar', {'as_of': SCHEDULE_AS_OF, 'from_date': '2024-02-29', 'until_date': '2024-02-29'}, 200),
    ('deadline-calendar', {'as_of': SCHEDULE_AS_OF, 'time_zone': 'US/Eastern'}, 200),
    ('service-preview', {'shift': SCHEDULE_SHIFT}, 200),
    ('service-preview', {'shift': SCHEDULE_SHIFT, 'min_start': SCHEDULE_AS_OF}, 200),
    ('deadline-calendar', {'as_of': SCHEDULE_AS_OF, 'from_date': '1900-02-29'}, 400),
    ('deadline-preview', {'as_of': '2024-02-29T00:00:00'}, 400),
    ('deadline-calendar', {'as_of': 'invalid'}, 403),
)
SCHEDULE_VALUES = {
    'preview': {'as_of': '2024-02-29T00:00:00.000001Z',
                'due': ['2024-02-28T23:59:59.999999Z', '2024-02-29T00:00:00.000001Z', None],
                'adjusted': ['2024-02-29T00:00:00.000000Z', '2024-02-29T00:00:00.000002Z', None]},
    'bounded': {'dates': ['2024-02-29', '2024-02-29'], 'periods': ['2024-02-29']},
    'eastern': {'zone': 'US/Eastern', 'periods': ['2024-02-28', None], 'total': '2',
                'first': '2024-02-28T23:59:59.999999Z', 'last': '2024-02-29T00:00:00.000001Z'},
    'service': {'id': '2', 'day': '2024-02-28', 'clock': '23:59:59.999999', 'elapsed': '00:00:00.000001',
                'start': '2024-02-29T00:00:00.000000Z', 'finish': '2024-02-29T00:00:00.000001Z', 'slack': '-1 23:59:59.999998'},
    'filtered': {'min': '2024-02-29T00:00:00.000001Z', 'total': '26', 'first': '3'},
    'errors': [[['from_date', 'invalid']], [['as_of', 'invalid']], 'not_authenticated'],
}
BROWSER_PERMISSIONS = (
    'godj.admin.access', 'helpdesk.view_category',
    'helpdesk.view_ticket', 'helpdesk.add_ticket', 'helpdesk.change_ticket', 'helpdesk.delete_ticket',
    'helpdesk.view_service_report', 'helpdesk.add_service_report', 'helpdesk.change_service_report', 'helpdesk.delete_service_report',
    'helpdesk.view_label', 'helpdesk.add_label', 'helpdesk.change_label', 'helpdesk.delete_label',
    'helpdesk.view_ticket_label', 'helpdesk.add_ticket_label', 'helpdesk.change_ticket_label', 'helpdesk.delete_ticket_label',
)
SUMMARY_CHECKS = (
    'summary navigation',
    'twenty groups on first page',
    'null priority retains exact metrics and excludes missing values',
    'numeric summary column: After raise',
    'numeric summary column: Closed tickets',
    'numeric summary column: Open rate',
    'numeric summary column: Total expected cost',
    'numeric summary column: Average effort',
    'numeric summary column: Total elapsed',
    'legacy maximum int64 is displayed exactly',
    'legacy maximum is preserved by CASE preview',
    'absent cost effort and elapsed use their fallback',
    'zero effort and elapsed keep their values beside a missing cost',
    'summary API distinguishes the missing cost from both present zero metrics',
    'registered display filters retain the API choices and basis points',
    'remaining seven groups',
    'current choice label',
    'legacy minimum int64 is displayed exactly',
    'no false next page',
    'filter resets page',
    'HAVING filters groups',
    'past-end page preserves filtered total',
    'past-end empty state',
    'page link preserves filter',
    'clear returns first unfiltered page',
    'derived open-rate filter uses basis points',
    'page link preserves derived rate filter',
    'pagination tags retain both filters in forward and backward requests',
    'API derived ratio retains integer truncation boundary',
    'malformed query rejected: /tickets/summary/?p=bad',
    'malformed query rejected: /api/tickets/summary/?p=1&p=2',
    'malformed query rejected: /tickets/summary/?min_open_basis_points=10001',
    'malformed query rejected: /api/tickets/summary/?min_open_basis_points=10001',
    'API keeps exact integer wire and group total',
    'summary response is not cached',
)

REPORT_STATUS_CHECKS = (
    'report status navigation',
    'twenty report rows on first page',
    'independent completion and closure flags',
    'report summary is escaped',
    'remaining ten report rows',
    'report filter resets page',
    'database comparison filters report rows',
    'report page link preserves comparison',
    'report filter has no false next page',
    'same-status filter retains five reports',
    'past-end report page retains filtered total',
    'previous report page preserves filter',
    'API report flags and total match',
    'API same-status filter matches',
    'malformed report query rejected: /service-reports/status/?p=bad',
    'malformed report query rejected: /api/service-reports/status/?comparison=unknown',
    'malformed report query rejected: /api/service-reports/status/?comparison=same&comparison=different',
    'report status response is not cached',
    'report status page contains no write form',
)


LABEL_USAGE_CHECKS = (
    'label usage navigation',
    'browser follows only present label page numbers',
    'twenty label rows and scoped total',
    'label collection metrics exclude missing values',
    'label name is escaped',
    'unused label preserves zero counts and missing metrics',
    'outside category label remains private',
    'default label cost adjustment',
    'default label elapsed scaling',
    'per-ticket adjusted label total',
    'remaining five label rows preserve filter',
    'usage filter resets page',
    'used filter removes empty relations',
    'used page link preserves usage filter',
    'used filter has no false next page',
    'unused filter retains the empty label',
    'past-end label page retains filtered total',
    'previous label page preserves filter',
    'API label metrics and group total match',
    'API unused label keeps required null metrics',
    'API per-ticket label cost adjustment',
    'API zero factor preserves missing label cost',
    'API elapsed fractions round only after the sum',
    'API elapsed decimal division keeps exact fractions',
    'API negative elapsed total rounds ties to even',
    'API zero elapsed factor preserves missing times',
    'malformed label usage query rejected: /labels/usage/?p=bad',
    'malformed label usage query rejected: /api/labels/usage/?usage=unknown',
    'malformed label usage query rejected: /api/labels/usage/?usage=used&usage=unused',
    'malformed label usage query rejected: /labels/usage/?factor=1.00',
    'malformed label usage query rejected: /api/labels/usage/?delta=0.001',
    'malformed label usage query rejected: /labels/usage/?elapsed_factor=1.00',
    'malformed label usage query rejected: /api/labels/usage/?elapsed_divisor=0',
    'malformed label usage query rejected: /labels/usage/?elapsed_divisor=-0',
    'malformed label usage query rejected: /api/labels/usage/?elapsed_divisor=0.00001',
    'label usage response is not cached',
    'label usage page contains no write form',
    'adjusted label totals visible for visual review',
)


COST_PREVIEW_CHECKS = (
    'cost preview navigation',
    'cost preview first page and total',
    'cost preview orders exact non-null costs first',
    'cost preview distinguishes missing costs',
    'cost preview second page preserves operands',
    'cost preview has no false next page',
    'cost preview operands reset page',
    'cost preview retains more than two fractional digits',
    'cost preview minimum filters computed values',
    'cost preview minimum preserves operands',
    'cost preview past-end page retains filtered total',
    'cost preview previous link preserves minimum',
    'cost preview clearing minimum preserves adjustment',
    'cost preview API exact strings and ordering',
    'cost preview API required null values',
    'cost preview zero factor retains null exclusion and stable ties',
    'malformed cost query rejected: /tickets/cost-preview/?factor=1.0',
    'malformed cost query rejected: /api/tickets/cost-preview/?factor=100',
    'malformed cost query rejected: /api/tickets/cost-preview/?delta=0.001',
    'malformed cost query rejected: /api/tickets/cost-preview/?min_cost=',
    'cost preview response is not cached',
    'cost preview contains no write form',
)



DEADLINE_PREVIEW_CHECKS = (
    'deadline preview navigation',
    'deadline preview entry requires an explicit reference',
    'deadline preview first page and scoped total',
    'deadline preview offset normalizes to explicit UTC microseconds',
    'deadline preview one microsecond crosses the leap-day boundary',
    'deadline preview positive remaining microsecond is exact',
    'deadline preview distinguishes all nullable outputs',
    'deadline preview second page retains reference and shift',
    'deadline preview has no false next page',
    'deadline preview submitted operands reset the page',
    'deadline preview minimum filters computed values and NULLs',
    'deadline preview minimum retains reference and shift',
    'deadline preview past-end retains filtered total',
    'deadline preview previous link retains every operand',
    'deadline preview clearing minimum preserves the reference',
    'deadline preview API preserves exact temporal strings and order',
    'deadline preview API retains required nullable values',
    'deadline preview default zero shift preserves actual zero and excludes NULL',
    'deadline preview negative shift retains floor-normalized microseconds',
    'deadline preview full-day shift crosses leap February',
    'deadline preview last allowed page retains total and reference',
    'deadline preview rejects missing API reference',
    'deadline preview rejects missing HTML reference',
    'deadline preview rejects invalid calendar dates',
    'deadline preview rejects empty duration',
    'deadline preview rejects duplicate reference',
    'deadline preview rejects unknown input',
    'deadline preview rejects noncanonical duration',
    'deadline preview valid range overflow fails the entire API',
    'deadline preview valid range overflow fails the entire HTML',
    'deadline preview response is private and uncached',
    'deadline preview contains no write form',
    'deadline preview reset does not substitute the current time',
    'deadline preview exact values visible for visual review',
)


DEADLINE_CALENDAR_CHECKS = (
    'deadline calendar navigation',
    'deadline calendar entry requires an explicit reference',
    'deadline calendar first page and scoped group total',
    'deadline calendar normalizes the explicit reference to UTC microseconds',
    'deadline calendar overdue open count and last microsecond instant',
    'deadline calendar closed tickets are never overdue',
    'deadline calendar unset group retains NULL instants and zero overdue',
    'deadline calendar has no false next page',
    'deadline calendar inclusive range resets page and excludes NULLs',
    'deadline calendar past-end page retains the filtered total',
    'deadline calendar previous page preserves reference and both bounds',
    'deadline calendar reference form retains the date range',
    'deadline calendar clear range retains the reference',
    'deadline calendar API envelope and date ordering match the page',
    'deadline calendar API exact counts and required nullable instants',
    'deadline calendar equal reference is not overdue',
    'deadline calendar inclusive equal date bounds retain one day',
    'deadline calendar last allowed page preserves a single date bound',
    'deadline calendar period selection retains bounds and filters period starts',
    'deadline calendar range form retains period and complete cross-day deadlines',
    'deadline calendar monthly empty page retains filtered total',
    'deadline calendar monthly previous link preserves all query context',
    'deadline calendar clear range retains the selected period',
    'deadline calendar week HTML and API exact periods and complete deadlines',
    'deadline calendar month HTML and API exact periods and complete deadlines',
    'deadline calendar quarter HTML and API exact periods and complete deadlines',
    'deadline calendar year HTML and API exact periods and complete deadlines',
    'deadline calendar defaults to explicit UTC',
    'deadline calendar local zone combines dates while preserving UTC instants',
    'deadline calendar range form retains zone and local date membership',
    'deadline calendar page links preserve the entire zoned query',
    'deadline calendar period form preserves zone and start bounds',
    'deadline calendar clear range preserves zone period and reference',
    'deadline calendar switching zones moves the business day',
    'deadline calendar API preserves aliases and exact local groups',
    'deadline calendar rejects an empty zone',
    'deadline calendar rejects an ambient zone',
    'deadline calendar rejects an unknown zone spelling',
    'deadline calendar rejects duplicate zones',
    'deadline calendar rejects an unsupported API period',
    'deadline calendar rejects a noncanonical HTML period',
    'deadline calendar rejects duplicate periods',
    'deadline calendar rejects missing API reference',
    'deadline calendar rejects missing HTML reference',
    'deadline calendar rejects an empty date bound',
    'deadline calendar rejects an invalid leap date',
    'deadline calendar rejects a noncanonical date',
    'deadline calendar rejects reversed HTML date range',
    'deadline calendar rejects reversed API date range',
    'deadline calendar rejects duplicate reference',
    'deadline calendar rejects a supplied category',
    'deadline calendar response is private and uncached',
    'deadline calendar contains no write form',
    'deadline calendar reset does not choose the current time',
    'deadline calendar exact values visible for visual review',
)


SERVICE_PREVIEW_CHECKS = (
    'service preview navigation',
    'service preview default zero shift and first scoped page',
    'service preview exact start finish and negative slack across leap midnight',
    'service preview midnight remains a real clock',
    'service preview missing elapsed retains the computed start',
    'service preview shift updates the schedule and exact slack',
    'service preview second page preserves the shift',
    'service preview has no false next page',
    'service preview independently missing date and clock propagate NULL',
    'service preview zero elapsed and missing deadline remain distinct',
    'service preview adjustment resets the page',
    'service preview minimum normalizes offset and submicroseconds',
    'service preview minimum filters adjusted starts before paging',
    'service preview filtered page preserves all inputs',
    'service preview past-end retains the filtered total',
    'service preview previous link retains every input',
    'service preview adjustment retains the minimum',
    'service preview clear minimum preserves shift',
    'service preview API exact envelope and ordering',
    'service preview API exact original and computed temporal values',
    'service preview API required NULL and zero duration',
    'service preview API normalized inclusive minimum',
    'service preview negative shift produces exact zero slack',
    'service preview full-day shift crosses leap February',
    'service preview last allowed page preserves total and minimum',
    'service preview rejects empty shift',
    'service preview rejects noncanonical shift',
    'service preview rejects empty minimum',
    'service preview rejects invalid calendar date',
    'service preview rejects missing offset',
    'service preview rejects duplicate input',
    'service preview rejects supplied category',
    'service preview rejects page outside its bound',
    'service preview overflow fails the entire API',
    'service preview overflow fails the entire HTML',
    'service preview response is private and uncached',
    'service preview contains no write form',
    'service preview reset restores explicit zero shift',
    'service preview complete schedule visible for visual review',
)


def verify_service_preview(result):
    cases = result.get('cases')
    if (type(result.get('passed')) is not int or result['passed'] != len(SERVICE_PREVIEW_CHECKS)
            or not isinstance(cases, list) or len(cases) != len(SERVICE_PREVIEW_CHECKS)
            or any(not isinstance(case, str) or not case for case in cases)
            or set(cases) != set(SERVICE_PREVIEW_CHECKS)):
        raise ValueError('service preview browser did not complete every declared check')
    return result


def expected_service_values(identity):
    day = None if identity in (1, 5) else '2024-02-28' if identity == 2 else '2024-02-29' if identity <= 6 else f'2024-03-{identity - 6:02}'
    wall = (None if identity in (1, 4) else '23:59:59.999999' if identity == 2
            else '00:00:00' if identity in (3, 5) else '12:00:00' if identity == 6 else '12:34:56')
    elapsed = {2: '00:00:00.000001', 3: '00:00:00.000002', 30: '00:00:00'}.get(identity)
    return {'service_on': day, 'service_at': wall, 'elapsed': elapsed}


def verify_deadline_calendar(result):
    cases = result.get('cases')
    if (type(result.get('passed')) is not int or result['passed'] != len(DEADLINE_CALENDAR_CHECKS)
            or not isinstance(cases, list) or len(cases) != len(DEADLINE_CALENDAR_CHECKS)
            or any(not isinstance(case, str) or not case for case in cases)
            or set(cases) != set(DEADLINE_CALENDAR_CHECKS)):
        raise ValueError('deadline calendar browser did not complete every declared check')
    return result


def verify_deadline_preview(result):
    cases = result.get('cases')
    if (type(result.get('passed')) is not int or result['passed'] != len(DEADLINE_PREVIEW_CHECKS)
            or not isinstance(cases, list) or len(cases) != len(DEADLINE_PREVIEW_CHECKS)
            or any(not isinstance(case, str) or not case for case in cases)
            or set(cases) != set(DEADLINE_PREVIEW_CHECKS)):
        raise ValueError('deadline preview browser did not complete every declared check')
    return result


def verify_cost_preview(result):
    cases = result.get('cases')
    if (type(result.get('passed')) is not int or result['passed'] != len(COST_PREVIEW_CHECKS)
            or not isinstance(cases, list) or len(cases) != len(COST_PREVIEW_CHECKS)
            or any(not isinstance(case, str) or not case for case in cases)
            or set(cases) != set(COST_PREVIEW_CHECKS)):
        raise ValueError('cost preview browser did not complete every declared check')
    return result


def verify_label_usage(result):
    cases = result.get('cases')
    if (type(result.get('passed')) is not int or result['passed'] != len(LABEL_USAGE_CHECKS)
            or not isinstance(cases, list) or len(cases) != len(LABEL_USAGE_CHECKS)
            or any(not isinstance(case, str) or not case for case in cases)
            or set(cases) != set(LABEL_USAGE_CHECKS)):
        raise ValueError('label usage browser did not complete every declared check')
    return result


def result_document(output):
    # The CLI can report a tool error in text even with process exit code zero.
    if re.search(r'^### Error\b', output, re.MULTILINE):
        raise ValueError('browser CLI reported an error')
    sections = re.split(r'^### Result\r?\n', output, flags=re.MULTILINE)
    if len(sections) != 2:
        raise ValueError('browser CLI did not publish exactly one result')
    result, end = json.JSONDecoder().raw_decode(sections[1].lstrip())
    trailing = sections[1].lstrip()[end:].lstrip()
    if trailing and not trailing.startswith('### '):
        raise ValueError('browser CLI result has unexpected trailing data')
    if not isinstance(result, dict):
        raise ValueError('browser CLI result is not an object')
    return result


def verify_summary(result):
    cases = result.get('cases')
    if (type(result.get('passed')) is not int or result['passed'] != len(SUMMARY_CHECKS) or not isinstance(cases, list) or len(cases) != len(SUMMARY_CHECKS)
            or any(not isinstance(case, str) or not case for case in cases)
            or set(cases) != set(SUMMARY_CHECKS)):
        raise ValueError('summary browser did not complete every declared check')
    return result


def verify_report_status(result):
    cases = result.get('cases')
    if (type(result.get('passed')) is not int or result['passed'] != len(REPORT_STATUS_CHECKS)
            or not isinstance(cases, list) or len(cases) != len(REPORT_STATUS_CHECKS)
            or any(not isinstance(case, str) or not case for case in cases)
            or set(cases) != set(REPORT_STATUS_CHECKS)):
        raise ValueError('report status browser did not complete every declared check')
    return result


def verify_selected_account(value):
    selected = value.get('selected_account')
    keys = {'model', 'domain', 'role_fingerprint', 'actor_id', 'active', 'staff', 'superuser', 'permissions', 'session_records'}
    if not isinstance(selected, dict) or set(selected) != keys:
        raise ValueError('browser omitted the selected-account native observation')
    hashes = (selected['domain'], selected['role_fingerprint'])
    grants = selected['permissions']
    if (selected['model'] != 'godj_identity.user'
            or any(not isinstance(item, str) or not re.fullmatch(r'[0-9a-f]{64}', item) or item == '0' * 64 for item in hashes)
            or not isinstance(selected['actor_id'], str) or not re.fullmatch(r'user-[0-9a-f]{64}', selected['actor_id'])
            or selected['active'] is not True or selected['staff'] is not True or selected['superuser'] is not False
            or type(selected['session_records']) is not int or not 1 <= selected['session_records'] <= 256
            or not isinstance(grants, list) or len(grants) != len(BROWSER_PERMISSIONS)
            or any(not isinstance(grant, str) for grant in grants) or set(grants) != set(BROWSER_PERMISSIONS)):
        raise ValueError('browser did not retain the selected staff account, explicit grants and native session')


def verify_ticket_editor(result, committed):
    rows = committed['committed_tickets']
    initial, total = result.get('initial'), result.get('total')
    if (type(initial) is not int or type(total) is not int or not 0 < initial < len(rows)
            or total != initial + 2 or not isinstance(result.get('row_ids'), list)
            or result['row_ids'] != [str(row['id']) for row in rows[:initial]]
            or result.get('groups') != [f'Ticket {n} of {total}' for n in range(1, total + 1)]
            or result.get('error_row_id') != str(rows[0]['id'])
            or result.get('error_field') != 'external_reference' or result.get('error_code') != 'invalid'
            or result.get('fallback_message') != 'Check this value.' or result.get('specific_message') != 'Enter a value.'
            or type(result.get('required_status')) is not int or result['required_status'] != 200
            or type(result.get('post_status')) is not int or result['post_status'] != 200 or result.get('input_retained') is not True):
        raise ValueError('ticket editor errors or group names differ from the reopened database')


def verify_committed(value):
    verify_selected_account(value)
    rows, links = value.get('committed_tickets'), value.get('committed_links')
    if (value.get('summary_read_only_unchanged') is not True
            or value.get('initial_summary_tickets') != 30
            or not isinstance(rows, list) or len(rows) != 30
            or any(not isinstance(row, dict) or type(row.get('id')) is not int for row in rows)
            or any(row.get('audit') not in (None, []) for row in rows)
            or len({row['id'] for row in rows}) != 30):
        raise ValueError('summary browser did not preserve all rows, links and audit')
    if (value.get('cost_preview_read_only_unchanged') is not True
            or any('expected_cost' not in row or row['expected_cost'] != {2: '0.1', 3: '0.2'}.get(row['id']) for row in rows)):
        raise ValueError('cost preview browser did not preserve every exact stored cost and NULL')
    due_at = {2: '2024-02-28T23:59:59.999999Z', 3: '2024-02-29T00:00:00.000001Z'}
    if (value.get('deadline_calendar_read_only_unchanged') is not True
            or value.get('deadline_preview_read_only_unchanged') is not True
            or any('due_at' not in row or row['due_at'] != due_at.get(row['id']) for row in rows)):
        raise ValueError('deadline preview browser did not preserve every stored microsecond and NULL')
    if (value.get('service_preview_read_only_unchanged') is not True
            or any(any(key not in row or row[key] != expected for key, expected in expected_service_values(row['id']).items()) for row in rows)):
        raise ValueError('service preview browser did not preserve every stored date, clock, duration and NULL')
    reports = value.get('committed_reports')
    if (value.get('report_status_read_only_unchanged') is not True
            or value.get('initial_status_reports') != 30
            or not isinstance(reports, list) or len(reports) != 30
            or any(not isinstance(row, dict) or type(row.get('id')) is not int or type(row.get('ticket')) is not int for row in reports)
            or any(row.get('audit') not in (None, []) for row in reports)
            or len({row['id'] for row in reports}) != 30
            or {row['ticket'] for row in reports} != {row['id'] for row in rows}):
        raise ValueError('report status browser did not preserve all reports, ticket bindings and audit')
    labels = value.get('committed_labels')
    expected_pairs = {(1, 1), (2, 1), (3, 1)} | {(1, label) for label in range(3, 27)}
    if (value.get('label_usage_read_only_unchanged') is not True
            or value.get('initial_usage_labels') != 26 or value.get('initial_usage_links') != 27
            or not isinstance(labels, list) or len(labels) != 26
            or any(not isinstance(row, dict) or type(row.get('id')) is not int
                   or row.get('category') != (2 if row['id'] == 26 else 1)
                   or row.get('audit') not in (None, []) for row in labels)
            or {row['id'] for row in labels} != set(range(1, 27))
            or not isinstance(links, list) or len(links) != 27
            or any(not isinstance(row, dict) or type(row.get('ID')) is not int
                   or type(row.get('TicketID')) is not int or type(row.get('LabelID')) is not int for row in links)
            or {row['ID'] for row in links} != set(range(1, 28))
            or {(row['TicketID'], row['LabelID']) for row in links} != expected_pairs):
        raise ValueError('label usage browser did not preserve labels, scoped links and audit')



def require_client_cases(actual, expected):
    if (not isinstance(actual, list) or len(actual) != len(expected)
            or not all(isinstance(v, str) for v in actual) or set(actual) != expected):
        raise ValueError('external TypeScript client omitted or duplicated a required entry')


def verify_typescript(result, package, assets):
    cases = result.get('cases')
    require_client_cases(cases, TYPESCRIPT_CHECKS)
    require_client_cases(package.get('wire_checks'), TYPESCRIPT_WIRE_CHECKS)
    require_client_cases(package.get('operations'), TYPESCRIPT_OPERATIONS)
    verify_package(package, ROOT / 'examples/helpdesk', assets, assets / 'openapi.json')
    requests = result.get('schedule_requests')
    if result.get('schedules') != SCHEDULE_VALUES or not isinstance(requests, list) or len(requests) != len(SCHEDULE_CALLS):
        raise ValueError('installed TypeScript client returned incomplete or different schedule results')
    for request, (route, query, status) in zip(requests, SCHEDULE_CALLS, strict=True):
        if not isinstance(request, list) or len(request) != 3 or request[0] != 'GET' or not isinstance(request[1], str) or request[2] != status:
            raise ValueError('unexpected Helpdesk schedule request or HTTP status')
        url = urlsplit(request[1])
        if (url.scheme or url.netloc or url.fragment or url.path != '/api/tickets/' + route + '/' or
                sorted(parse_qsl(url.query, keep_blank_values=True, strict_parsing=True)) != sorted(query.items())):
            raise ValueError('the browser requested different schedule parameters')
    return {'cases': cases, 'package': package, 'schedules': result['schedules'], 'schedule_requests': requests}


def ticket_requests(seed, created, low, normal):
    collection = '/api/tickets/'
    def detail(pk):
        return collection + pk + '/'
    bulk = collection + 'bulk/'
    return [
        ['GET', collection, 200], ['POST', collection, 201], ['GET', detail(created), 200],
        ['PATCH', detail(created), 200], ['PUT', detail(created), 200], ['POST', bulk, 400], ['POST', bulk, 201],
        ['PATCH', bulk, 200], ['POST', collection + 'raise-priority/', 200],
        *[['DELETE', detail(pk), 204] for pk in (created, low, normal)], ['GET', detail(created), 404],
        ['PATCH', detail(seed), 200], ['GET', collection, 200],
    ]


def verify_ticket_writes(result, native):
    data, row = result.get('tickets'), native.get('ticket')
    if not isinstance(data, dict) or not isinstance(row, dict) or not isinstance(data.get('bulk'), list) or len(data['bulk']) != 2:
        raise ValueError('missing installed ticket client or native result')
    ids = [data.get('id'), data.get('created'), *data['bulk']]
    if (any(not isinstance(v, str) or not re.fullmatch(r'[1-9][0-9]{0,18}', v) or int(v) >= 1 << 63 for v in ids)
            or len(set(ids)) != 4 or data.get('remaining') != [ids[0]]):
        raise ValueError('wrong retained or deleted ticket IDs')
    if result.get('ticket_requests') != ticket_requests(*ids):
        raise ValueError('ticket HTTP paths, methods or statuses differ')
    text = '{"amount":9007199254740993,"decimal":1.2300,"nested":[null,"text"],"scientific":1e+80}'
    digest = base64.b64encode(hashlib.sha256(text.encode()).digest()).decode()
    reference = 'ec3f1530-c1ce-4e26-a0b0-4e4a24e37b20'
    expected = {'id': int(ids[0]), 'subject': 'Existing browser ticket', 'priority': 1, 'reference': reference, 'json': text, 'base64': digest}
    if row != expected or type(row.get('id')) is not int or type(row.get('priority')) is not int:
        raise ValueError('reopened ticket differs from the stored fields and payload SHA-256')
    if (data.get('created_json') != text or data.get('retained_json') != text or data.get('updated_json') != '[-0,1.00e-4]'
            or data.get('uuid') != reference or data.get('created_base64') != digest or data.get('base64') != digest
            or data.get('priorities') != [[ids[3], '1'], [ids[2], '0']] or data.get('rejected_fields') != [['external_reference', 'unique', '1']]):
        raise ValueError('ticket choices, exact JSON, binary digest or bulk validation differ from the browser')


def verify_client_writes(result, native):
    require_client_cases(result.get('cases'), TYPESCRIPT_WRITE_CHECKS)
    verify_selected_account(native)
    ids = [result.get(key) for key in ('deleted_id', 'retained_id')]
    if any(not isinstance(value, str) or not re.fullmatch(r'[1-9][0-9]{0,18}', value) for value in ids):
        raise ValueError('invalid object ID from the browser client')
    deleted, retained = (int(value) for value in ids)
    if deleted == retained or any(n <= 2 or n >= 1 << 63 for n in (deleted, retained)):
        raise ValueError('browser writes did not create two distinct labels')
    for field, expected in [('label_audit_count', 1), ('ticket_count', 1), ('link_count', 0)]:
        if type(native.get(field)) is not int or native[field] != expected:
            raise ValueError('unexpected committed ' + field)
    rows = native.get('labels')
    expected = [(1, 'Desk & <one>'), (2, 'Spare __prefix__'), (retained, 'SDK retained')]
    if not isinstance(rows, list) or len(rows) != len(expected):
        raise ValueError('unexpected committed labels')
    for row, (pk, name) in zip(rows, expected):
        if (not isinstance(row, dict) or type(row.get('id')) is not int or row['id'] != pk or row.get('name') != name
                or type(row.get('category')) is not int or row['category'] != 1 or not isinstance(row.get('audit'), list)
                or len(row['audit']) != int(pk == retained)):
            raise ValueError('browser response and committed label differ')
    event = rows[-1]['audit'][0]
    account = native['selected_account']
    if (not isinstance(event, dict) or event.get('domain') != account['domain'] or event.get('actor_id') != account['actor_id']
            or event.get('model') != 'helpdesk.label' or event.get('object_id') != retained or event.get('action') != 'add'
            or event.get('changed_fields') not in (None, []) or type(event.get('sequence')) is not int or event['sequence'] <= 0):
        raise ValueError('missing durable label creation audit for the selected account')
    verify_ticket_writes(result, native)
    return result



def start_fixture(binary, environment, stdout, stderr):
    with stdout.open('wb') as out, stderr.open('wb') as err:
        return subprocess.Popen([str(binary)], cwd=ROOT, env=environment, stdout=out, stderr=err)


def fixture_address(process, stdout):
    deadline = time.monotonic() + 60
    while time.monotonic() < deadline:
        lines = stdout.read_text().splitlines()
        if (len(lines) >= 2 and re.fullmatch(r'http://127\.0\.0\.1:[0-9]+/admin/tickets/', lines[0])
                and lines[1] == 'fixture_pid=' + str(process.pid)):
            return lines[0]
        if process.poll() is not None:
            raise ValueError('browser fixture stopped before readiness')
        time.sleep(.1)
    raise ValueError('browser fixture readiness timed out')


def stop_fixture(process):
    if process.poll() is None:
        process.send_signal(signal.SIGTERM)
    try:
        return process.wait(timeout=20)
    except subprocess.TimeoutExpired:
        process.kill()
        process.wait()
        raise


def exercise_explorer(browser, scope=None):
    probe = (FIXTURE / 'explorer_probe.js').read_text().strip()
    return result_document(browser('explorer', 'run-code', f'page => ({probe})(page, {json.dumps(scope)})'))


def verify_localized_form(result, native):
    clock = "15:04:05.123456"
    wire = ["1234.50", "2026-12-11", clock, "2026-12-11T15:04:05.123456Z"]
    samples = json.loads(VALIDATION_REFERENCE.read_bytes())["samples"]
    expected = {
        "chrome": [["fr", "Administration", "Déconnexion", "Enregistrer"], ["en", "Administration", "Log out", "Save"]],
        "validation": [
            [["expected_cost", "invalid", samples[tag]["decimal"], tag, True],
             ["service_on", "invalid", samples[tag]["date"], tag, True]] for tag in ("fr", "en")
        ],
        "englishRejected": ["many", "2026-02-31"],
        "rowValidation": [["tickets-0-service_on", "invalid", samples["fr"]["date"], "fr", True]],
        "rowInput": "31/02/2026",
        "languages": ["fr", "en"],
        "errors": [["expected_cost", "invalid"], ["service_on", "invalid"]],
        "rejected": ["1\u202f234,50", "31/02/2026"],
        "french": ["1\u00a0234,50", "11/12/2026", clock, "11/12/2026 " + clock],
        "english": ["1,234.50", "2026-12-11", clock, "2026-12-11 " + clock],
        "wire": wire,
        "read": [
            [["fr", "11 décembre 2026", wire[1], wire[1], "", ""], ["fr", "15:04", "15:04:05.123", clock, "", ""],
             ["fr", "11 décembre 2026 15:04", "2026-12-11T15:04:05.123Z", wire[3], "UTC", "+00:00"]],
            [["en", "Dec. 11, 2026", wire[1], wire[1], "", ""], ["en", "3:04 p.m.", "15:04:05.123", clock, "", ""],
             ["en", "Dec. 11, 2026, 3:04 p.m.", "2026-12-11T15:04:05.123Z", wire[3], "UTC", "+00:00"]],
        ],
        "formset": ["1\u00a0234,50", "11/12/2026", "1"],
    }
    if result != expected or native.get("localized_form") != wire:
        raise ValueError("localized forms, canonical API and reopened SQLite differ: " + repr(result))
    return result


def exercise_writing_client(binary, environment, assets, config, expected_browser, output, browser, reference):
    with tempfile.TemporaryDirectory(prefix='helpdesk-client-writes-', dir=binary.parent) as directory:
        directory = Path(directory)
        fixture_tmp, client = directory / 'fixture', directory / 'client'
        fixture_tmp.mkdir()
        client.mkdir()
        shutil.copyfile(assets / 'consumer.js', client / 'consumer.js')
        stdout, stderr = output / 'client-write-fixture.stdout', output / 'client-write-fixture.stderr'
        process = start_fixture(binary, environment | {'GODJ_BROWSER_SUMMARY': '0', 'GODJ_BROWSER_CLIENT_WRITES': '1',
            'GODJ_BROWSER_CLIENT_DIR': str(client), 'TMPDIR': str(fixture_tmp)}, stdout, stderr)
        opened = False
        try:
            address = fixture_address(process, stdout)
            opened = True
            browser('open', 'open', address, '--config=' + str(config))
            browser('initial-snapshot', 'snapshot')
            login = result_document(browser('login', 'run-code', '--filename', str(FIXTURE / 'login_probe.js')))
            if login != {'authenticated': True, 'browser_version': expected_browser}:
                raise ValueError('write fixture login or Chromium version differs')
            result = result_document(browser('client', 'run-code', '--filename', str(FIXTURE / 'typescript_probe.js')))
            explorer = exercise_explorer(browser)
            probe = (FIXTURE / 'localized_form_probe.js').read_text().strip()
            ticket_id = json.dumps(result['tickets']['id'])
            localized = result_document(browser('localized-form', 'run-code', f'page => ({probe})(page, {ticket_id})'))
        finally:
            try:
                if opened:
                    browser('close', 'close')
            finally:
                code = stop_fixture(process)
        if code != 0 or stderr.stat().st_size or list(fixture_tmp.iterdir()):
            raise ValueError('write fixture shutdown or database cleanup failed')
        native = json.loads(stdout.read_text().splitlines()[-1])
        proof = verify_client_writes(result, native)
        verify_explorer_writes(explorer, (assets / 'openapi.json').read_bytes(), native, proof, reference)
        return {'browser_closed': True, 'fixture_database_removed': True, 'fixture_exit_code': code,
                'schema_sha256': explorer['schema_sha256'],
                'bundle_sha256': hashlib.sha256((client / 'consumer.js').read_bytes()).hexdigest(), **proof}, explorer, verify_localized_form(localized, native)


def run(node_tools, output, typescript_tools=ROOT / 'api/openapi/typescript'):
    output.mkdir(parents=True, exist_ok=False)
    node_tools = node_tools.resolve(strict=True)
    cli = node_tools / 'node_modules/@playwright/cli/playwright-cli.js'
    package = json.loads((node_tools / 'node_modules/@playwright/cli/package.json').read_text())
    core = node_tools / 'node_modules/playwright-core'
    core_version = json.loads((core / 'package.json').read_text())['version']
    if package['version'] != '0.1.22' or core_version != '1.64.0-alpha-1790635538000':
        raise ValueError('browser CLI differs from the locked tools')
    expected_browser = next(b['browserVersion'] for b in json.loads((core / 'browsers.json').read_text())['browsers'] if b['name'] == 'chromium')
    reference_bytes = (ROOT / 'api/openapi/browse/testdata/object-scope-drf318.json').read_bytes()
    reference = json.loads(reference_bytes)
    receipt = {'pass': False, 'commands': [], 'cli_version': package['version'], 'core_version': core_version,
               'source_checkout': subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip(),
               'source_tree': subprocess.check_output(['git', 'rev-parse', 'HEAD^{tree}'], cwd=ROOT, text=True).strip(),
               'probe_sha256': hashlib.sha256((FIXTURE / 'summary_probe.js').read_bytes()).hexdigest(),
               'editor_errors_probe_sha256': hashlib.sha256((FIXTURE / 'ticket_editor_errors_probe.js').read_bytes()).hexdigest(),
               'report_status_probe_sha256': hashlib.sha256((FIXTURE / 'report_status_probe.js').read_bytes()).hexdigest(),
               'label_usage_probe_sha256': hashlib.sha256((FIXTURE / 'label_usage_probe.js').read_bytes()).hexdigest(),
               'typescript_probe_sha256': hashlib.sha256((FIXTURE / 'typescript_probe.js').read_bytes()).hexdigest(),
               'explorer_probe_sha256': hashlib.sha256((FIXTURE / 'explorer_probe.js').read_bytes()).hexdigest(),
               'explorer_reference_sha256': hashlib.sha256(reference_bytes).hexdigest(),
               'validation_reference_sha256': hashlib.sha256(VALIDATION_REFERENCE.read_bytes()).hexdigest(),
               'localized_form_probe_sha256': hashlib.sha256((FIXTURE / 'localized_form_probe.js').read_bytes()).hexdigest(),
               'cost_preview_probe_sha256': hashlib.sha256((FIXTURE / 'cost_preview_probe.js').read_bytes()).hexdigest(),
               'deadline_preview_probe_sha256': hashlib.sha256((FIXTURE / 'deadline_preview_probe.js').read_bytes()).hexdigest(),
               'deadline_calendar_probe_sha256': hashlib.sha256((FIXTURE / 'deadline_calendar_probe.js').read_bytes()).hexdigest(),
               'service_preview_probe_sha256': hashlib.sha256((FIXTURE / 'service_preview_probe.js').read_bytes()).hexdigest()}
    environment = os.environ | {'CI': '1', 'NO_UPDATE_NOTIFIER': '1', 'GOENV': 'off', 'GOWORK': 'off',
                                'GOTOOLCHAIN': 'local', 'GOCACHEPROG': '', 'GOPROXY': 'off',
                                'GONOPROXY': 'none', 'GOSUMDB': 'off', 'GOFLAGS': '-mod=readonly'}
    session_name = 'godj-summary-' + str(os.getpid())

    def command(name, arguments, timeout=60):
        path = output / (name + '.log')
        with path.open('wb') as destination:
            child = subprocess.Popen(arguments, cwd=ROOT, env=environment, stdout=destination,
                                     stderr=subprocess.STDOUT, start_new_session=True)
            try:
                code = child.wait(timeout=timeout)
            except BaseException:
                # Go compiler descendants share this owned process group. The
                # CLI's named daemon is closed separately in the outer finally.
                try:
                    os.killpg(child.pid, signal.SIGTERM)
                except ProcessLookupError:
                    pass
                try:
                    child.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    os.killpg(child.pid, signal.SIGKILL)
                    child.wait()
                receipt['commands'].append({'name': name, 'interrupted': True,
                                            'log_sha256': hashlib.sha256(path.read_bytes()).hexdigest()})
                raise
        receipt['commands'].append({'name': name, 'exit_code': code,
                                    'log_sha256': hashlib.sha256(path.read_bytes()).hexdigest()})
        if code != 0:
            raise ValueError('browser command failed: ' + name)
        text = path.read_text()
        if re.search(r'^### Error\b', text, re.MULTILINE):
            raise ValueError('browser command reported an error: ' + name)
        return text

    def browser(name, *arguments):
        return command(name, ['node', str(cli), '-s=' + session_name, *arguments])

    def write_browser(name, *arguments):
        return command('client-write-' + name, ['node', str(cli), '-s=' + session_name + '-write', *arguments])

    failure = None
    process = None
    opened = False
    with tempfile.TemporaryDirectory(prefix='helpdesk-browser-', dir=output.parent) as temporary:
        temporary = Path(temporary)
        fixture_tmp = temporary / 'fixture'
        fixture_tmp.mkdir()
        client_assets = temporary / 'browser-client'
        client_assets.mkdir()
        binary = temporary / 'helpdesk'
        try:
            receipt['node_version'] = command('node-version', ['node', '--version']).strip()
            command('build', ['go', 'build', '-trimpath', '-o', str(binary), './examples/helpdesk/testdata/browser'], 240)
            browser_path = command('browser-path', ['node', '-e', 'process.stdout.write(require(process.argv[1]).chromium.executablePath())', str(node_tools / 'node_modules/playwright')]).strip()
            if not Path(browser_path).is_file():
                raise ValueError('pinned Chromium is not installed')
            config = temporary / 'cli.json'
            config.write_text(json.dumps({'browser': {'browserName': 'chromium', 'isolated': True,
                                                       'launchOptions': {'executablePath': browser_path, 'headless': True},
                                                       'contextOptions': {'extraHTTPHeaders': {'Accept-Language': 'en-US'},
                                                                          'viewport': {'width': 1440, 'height': 1100}}},
                                          'outputDir': str(output), 'outputMode': 'stdout',
                                          'timeouts': {'action': 10000, 'navigation': 20000}}))
            stdout, stderr = output / 'fixture.stdout', output / 'fixture.stderr'
            process = start_fixture(binary, environment | {'GODJ_BROWSER_SUMMARY': '1', 'GODJ_BROWSER_CLIENT_WRITES': '0',
                'GODJ_BROWSER_CLIENT_DIR': str(client_assets), 'TMPDIR': str(fixture_tmp)}, stdout, stderr)
            address = fixture_address(process, stdout)
            # Even a failed open may have started the named session.
            opened = True
            browser('open', 'open', address, '--config=' + str(config))
            browser('initial-snapshot', 'snapshot')
            login = result_document(browser('login', 'run-code', '--filename', str(FIXTURE / 'login_probe.js')))
            if login != {'authenticated': True, 'browser_version': expected_browser}:
                raise ValueError('login or actual Chromium version differs from the required fixture')
            receipt['browser_version'] = login['browser_version']
            matches = re.findall(r'^explorer_labels=([1-9][0-9]*),([1-9][0-9]*)$', stdout.read_text(), re.MULTILINE)
            if len(matches) != 1:
                raise ValueError('expected the two label IDs from the native fixture')
            selected, outside = map(int, matches[0])
            explorer = exercise_explorer(browser, {'selected': selected, 'outside': outside})
            source = explorer.pop('document').encode('utf-8')
            if hashlib.sha256(source).hexdigest() != explorer['schema_sha256']:
                raise ValueError('the downloaded OpenAPI differs from the Chromium response')
            (client_assets / 'openapi.json').write_bytes(source)
            receipt['explorer_read'] = explorer
            package = json.loads(command('package-typescript-client', [
                'node', str(typescript_tools / 'verify-client.mjs'), str(ROOT), str(client_assets)], 180))
            client = result_document(browser('typescript-client', 'run-code', '--filename', str(FIXTURE / 'typescript_probe.js')))
            receipt['typescript_client'] = verify_typescript(client, package, client_assets)
            sdk_evidence = output / 'typescript'
            sdk_evidence.mkdir()
            for name in ('client.tgz', 'openapi.json', 'consumer.js'):
                shutil.copyfile(client_assets / name, sdk_evidence / name)
            receipt['summary'] = verify_summary(result_document(browser('summary', 'run-code', '--filename', str(FIXTURE / 'summary_probe.js'))))
            browser('screenshot', 'screenshot', '--filename=' + str(output / 'summary-desktop.png'))
            screenshot = output / 'summary-desktop.png'
            if not screenshot.read_bytes().startswith(b'\x89PNG\r\n\x1a\n') or screenshot.stat().st_size < 1000:
                raise ValueError('browser did not produce the summary screenshot')
            receipt['report_status'] = verify_report_status(result_document(browser('report-status', 'run-code', '--filename', str(FIXTURE / 'report_status_probe.js'))))
            browser('report-screenshot', 'screenshot', '--filename=' + str(output / 'report-status-desktop.png'))
            report_screenshot = output / 'report-status-desktop.png'
            if not report_screenshot.read_bytes().startswith(b'\x89PNG\r\n\x1a\n') or report_screenshot.stat().st_size < 1000:
                raise ValueError('browser did not produce the report status screenshot')
            receipt['label_usage'] = verify_label_usage(result_document(browser('label-usage', 'run-code', '--filename', str(FIXTURE / 'label_usage_probe.js'))))
            browser('label-usage-screenshot', 'screenshot', '--filename=' + str(output / 'label-usage-desktop.png'))
            label_screenshot = output / 'label-usage-desktop.png'
            if not label_screenshot.read_bytes().startswith(b'\x89PNG\r\n\x1a\n') or label_screenshot.stat().st_size < 1000:
                raise ValueError('browser did not produce the label usage screenshot')
            receipt['cost_preview'] = verify_cost_preview(result_document(browser('cost-preview', 'run-code', '--filename', str(FIXTURE / 'cost_preview_probe.js'))))
            browser('cost-preview-screenshot', 'screenshot', '--filename=' + str(output / 'cost-preview-desktop.png'))
            cost_screenshot = output / 'cost-preview-desktop.png'
            if not cost_screenshot.read_bytes().startswith(b'\x89PNG\r\n\x1a\n') or cost_screenshot.stat().st_size < 1000:
                raise ValueError('browser did not produce the cost preview screenshot')
            receipt['deadline_preview'] = verify_deadline_preview(result_document(browser('deadline-preview', 'run-code', '--filename', str(FIXTURE / 'deadline_preview_probe.js'))))
            browser('deadline-preview-screenshot', 'screenshot', '--filename=' + str(output / 'deadline-preview-desktop.png'))
            deadline_screenshot = output / 'deadline-preview-desktop.png'
            if not deadline_screenshot.read_bytes().startswith(b'\x89PNG\r\n\x1a\n') or deadline_screenshot.stat().st_size < 1000:
                raise ValueError('browser did not produce the deadline preview screenshot')

            receipt['deadline_calendar'] = verify_deadline_calendar(result_document(browser('deadline-calendar', 'run-code', '--filename', str(FIXTURE / 'deadline_calendar_probe.js'))))
            browser('deadline-calendar-screenshot', 'screenshot', '--filename=' + str(output / 'deadline-calendar-desktop.png'))
            calendar_screenshot = output / 'deadline-calendar-desktop.png'
            if not calendar_screenshot.read_bytes().startswith(b'\x89PNG\r\n\x1a\n') or calendar_screenshot.stat().st_size < 1000:
                raise ValueError('browser did not produce the deadline calendar screenshot')

            receipt['service_preview'] = verify_service_preview(result_document(browser('service-preview', 'run-code', '--filename', str(FIXTURE / 'service_preview_probe.js'))))
            browser('service-preview-screenshot', 'screenshot', '--filename=' + str(output / 'service-preview-desktop.png'))
            service_screenshot = output / 'service-preview-desktop.png'
            if not service_screenshot.read_bytes().startswith(b'\x89PNG\r\n\x1a\n') or service_screenshot.stat().st_size < 1000:
                raise ValueError('browser did not produce the service preview screenshot')
            receipt['ticket_editor_errors'] = result_document(browser('ticket-editor-errors', 'run-code', '--filename',
                                                                     str(FIXTURE / 'ticket_editor_errors_probe.js')))

        except Exception as error:
            failure = error
        finally:
            if opened:
                try:
                    browser('close', 'close')
                    receipt['browser_closed'] = True
                except Exception as error:
                    receipt['browser_closed'] = False
                    failure = failure or error
            if process is not None:
                try:
                    receipt['fixture_exit_code'] = stop_fixture(process)
                except subprocess.TimeoutExpired as error:
                    failure = failure or error
                if receipt.get('fixture_exit_code') != 0:
                    failure = failure or ValueError('browser fixture did not finish successfully')
            try:
                committed = json.loads((output / 'fixture.stdout').read_text().splitlines()[-1])
                verify_committed(committed)
                verify_ticket_editor(receipt['ticket_editor_errors'], committed)
                verify_explorer_read(receipt['explorer_read'], (client_assets / 'openapi.json').read_bytes(), committed, reference)
                receipt['native_read_only_verified'] = True
                if (output / 'fixture.stderr').stat().st_size != 0 or list(fixture_tmp.iterdir()):
                    raise ValueError('browser fixture reported an error or left its database directory')
                receipt['fixture_database_removed'] = True
            except Exception as error:
                failure = failure or error
        if failure is None:
            try:
                receipt['typescript_writes'], receipt['explorer_writes'], receipt['localized_form'] = exercise_writing_client(binary, environment, client_assets, config,
                    expected_browser, output, write_browser, reference)
            except Exception as error:
                failure = error
    receipt['pass'] = failure is None
    receipt['files'] = {str(path.relative_to(output)): hashlib.sha256(path.read_bytes()).hexdigest()
                        for path in sorted(output.rglob('*')) if path.is_file()}
    (output / 'receipt.json').write_text(json.dumps(receipt, sort_keys=True, indent=2) + '\n')
    print(json.dumps({'helpdesk_browser_verified': receipt['pass'], 'output': str(output)}), flush=True)
    if failure:
        raise failure


if __name__ == '__main__':
    def interrupted(signum, frame):
        # Give the owned browser/server cleanup a chance after CI cancellation.
        signal.signal(signal.SIGINT, signal.SIG_IGN)
        signal.signal(signal.SIGTERM, signal.SIG_IGN)
        raise RuntimeError('browser verification interrupted')

    signal.signal(signal.SIGINT, interrupted)
    signal.signal(signal.SIGTERM, interrupted)
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--node-tools', type=Path, required=True)
    parser.add_argument('--typescript-tools', type=Path, default=ROOT / 'api/openapi/typescript')
    parser.add_argument('--output-dir', type=Path, required=True)
    args = parser.parse_args()
    run(args.node_tools, args.output_dir.resolve(), args.typescript_tools.resolve())
