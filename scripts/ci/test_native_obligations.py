"""Negative controls for the native subset and Darwin compile-only contracts."""

from collections import Counter
from copy import deepcopy
import hashlib
import json
import os
import shutil
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from darwin_compile import ARCHES, verify_target
from native_evidence import build_coordinate, outputs, strict_events, suite_identity, verify, verify_module
from native_receipts import contracts, expected_jobs
from native_suites import CHILDREN, MODULE_CHILDREN, ROOT, CONSUMER, CUSTOM, GENERATED, manifest
from platform_policy import CONTRACT
from project_artifacts import producers, validated_producers


def generated_fixture(directory, source):
    """Complete offline reader fixture. Execution evidence comes from native CI."""

    def write_json(path, data):
        path.write_text(json.dumps(data) + '\n')

    def stream(package, tests, messages=()):
        records = [{'Action': 'start', 'Package': package}]
        records.extend({'Action': 'run', 'Package': package, 'Test': name} for name in tests)
        records.extend(
            {'Action': 'output', 'Package': package, 'Test': tests[-1], 'Output': msg + '\n'}
            for msg in messages
        )
        records.extend({'Action': 'pass', 'Package': package, 'Test': name} for name in reversed(tests))
        return [*records, {'Action': 'pass', 'Package': package}]

    def write_events(name, records):
        (directory / name).write_text(''.join(json.dumps(e) + '\n' for e in records))

    identity = suite_identity('darwin-generated-native', 'normal', source)
    write_json(directory / 'native.json', identity)
    settings = [
        {'Key': k, 'Value': v} for k, v in {'GOOS': 'darwin', 'GOARCH': 'arm64', 'CGO_ENABLED': '1'}.items()
    ]
    write_json(
        directory / 'builds.json',
        {CONSUMER: {'info': {'Path': CONSUMER + '.test', 'Settings': settings}, 'sha256': '1' * 64}},
    )
    for i, row in enumerate(identity['manifest']):
        tests = row['tests']
        records = stream(row['package'], tests)
        if tests[0].startswith('TestGeneratedFirstAccountParent'):
            identity_fields = 'source=' + 'a' * 64 + ' binary=' + 'b' * 64
            lines = [
                (
                    tests[0],
                    f'GODJ_FIRST_ACCOUNT_OBSERVER {identity_fields} goos=darwin goarch=arm64 cgo=1 race=false go=go1.26.5 trimpath=true elapsed_us=1',
                )
            ]
            for test in tests[1:]:
                actions = ['init', 'inspect', 'inspect']
                if test.endswith('/not_fresh'):
                    actions.append('inspect')
                for action in actions:
                    lines.append(
                        (
                            test,
                            f'GODJ_FIRST_ACCOUNT_OBSERVE {identity_fields} action={action} pid={len(lines) + 1} elapsed_us=1',
                        )
                    )
                lines.append((test, 'GODJ_FIRST_ACCOUNT_PUBLIC elapsed_us=1'))
                if test.endswith('/not_fresh'):
                    lines.append((test, 'GODJ_FIRST_ACCOUNT_PUBLIC elapsed_us=1'))
            records[1 + len(tests) : 1 + len(tests)] = [
                {'Action': 'output', 'Package': row['package'], 'Test': t, 'Output': line + '\n'}
                for t, line in lines
            ]
        write_events(f'batch-{i}.json', records)

    sdk = directory / 'sdk/baseline/sqlite'
    sdk.mkdir(parents=True)
    for name in ('go.mod', 'go.sum', 'ogen.yml', 'LICENSE.ogen', 'NOTICE.md'):
        shutil.copyfile(ROOT / 'api/openapi/consumertest/testdata/client' / name, sdk / name)
    for name, template in [('main.go', 'client_main.go.txt'), ('scenario.go', 'client_baseline.go.txt')]:
        shutil.copyfile(ROOT / 'codegen/consumertest/testdata/modelresource' / template, sdk / name)
    (sdk / 'inventoryapi').mkdir()
    (sdk / 'inventoryapi/api.go').write_text('package inventoryapi\n')
    write_json(sdk / 'schema.json', {})
    files = {
        p.relative_to(sdk).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
        for p in sdk.rglob('*')
        if p.is_file()
    }
    client = {
        'race': False,
        'evolved': False,
        'rows': {'old': 1, 'default': 2, 'value': 3},
        'checks': 'malformed_credentials invalid_credentials prior_permission model_defaults typed_write response_projection request_projection normalized_input invalid_length canceled_request'.split(),
    }
    write_json(sdk / 'client-receipt.json', client)
    receipt = {
        'source_files': files,
        'client': client,
        'version': 'baseline',
        'vendor': 'sqlite',
        'http_requests': 6,
        'document_sha256': files['schema.json'],
        'receipt_sha256': hashlib.sha256((sdk / 'client-receipt.json').read_bytes()).hexdigest(),
        'executable_sha256': '2' * 64,
        'build_flags': '-mod=readonly -trimpath',
    }
    write_json(sdk / 'evidence.json', receipt)
    coordinate = 'goos=darwin goarch=arm64 cgo=1 race=false'
    messages = {
        'mode': ['GODJ_CHILD_MODE ' + coordinate],
        'sdk': [
            'GODJ_SDK_MODE ' + coordinate,
            'model resource generated client evidence: ' + json.dumps(receipt),
        ],
    }
    for name, (package, tests) in CHILDREN.items():
        write_events(name + '-child.json', stream(package, tests, messages.get(name, ())))
    for name, (module, tested, tests, empty) in MODULE_CHILDREN.items():
        records = stream(module + '/' + tested, tests)
        for suffix in empty:
            package = module + '/' + suffix
            records.extend(
                [
                    {'Action': 'start', 'Package': package},
                    {
                        'Action': 'output',
                        'Package': package,
                        'Output': '?   ' + package + ' [no test files]\n',
                    },
                    {'Action': 'skip', 'Package': package},
                ]
            )
        write_events(name + '-child.json', records)
    return identity


class NativeObligationsTests(unittest.TestCase):
    def test_unreviewed_sqlite_test_inputs_fall_back_to_full_compilation(self):
        from darwin_boundary import SQLITE_TEST_FILES, sqlite_test_inputs
        with tempfile.TemporaryDirectory() as temp:
            package = Path(temp)
            active = set(SQLITE_TEST_FILES) | {'other_test.go'}
            original = b'package sqlite\n'
            for name in active:
                (package / name).write_bytes(original)
            material = b''.join(name.encode() + bytes([0]) + hashlib.sha256(original).digest()
                                for name in sorted(active))
            with patch('darwin_boundary.REVIEWED_TEST_INPUTS', hashlib.sha256(material).hexdigest()):
                kept, omitted = sqlite_test_inputs(package, active)
                self.assertEqual(set(kept), set(SQLITE_TEST_FILES))
                self.assertEqual(omitted, ['other_test.go'])
                for name in ('other_test.go', SQLITE_TEST_FILES[0]):
                    (package / name).write_text('package sqlite\nvar registered = registerFixture()\n')
                    self.assertEqual(sqlite_test_inputs(package, active)[1], [])
                    (package / name).write_bytes(original)
                (package / 'new_test.go').write_bytes(original)
                self.assertEqual(sqlite_test_inputs(package, active | {'new_test.go'})[1], [])
                self.assertEqual(sqlite_test_inputs(package, active - {SQLITE_TEST_FILES[0]})[1], [])
            with self.assertRaises(ValueError):
                sqlite_test_inputs(package, {'../outside_test.go'})

    def test_intel_sqlite_requires_the_active_sources_for_its_own_coordinate(self):
        from darwin_boundary import SQLITE_TEST_FILES, expected_sqlite_inputs, sqlite_listing, verify_sqlite_inputs

        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            path = directory / 'darwin-native-sqlite-inputs.json'
            for mode in ('normal', 'cgo0'):
                original = expected_sqlite_inputs('amd64', mode)
                env = {**os.environ, 'GOOS': 'darwin', 'GOARCH': 'amd64', 'CGO_ENABLED': '0' if mode == 'cgo0' else '1'}
                listing = sqlite_listing(mode, env)
                active = set(listing.get('TestGoFiles', []) + listing.get('XTestGoFiles', []))
                kept, omitted = set(original['tests']), set(original['other_test_files'])
                self.assertEqual(kept | omitted, active)
                self.assertTrue(kept.isdisjoint(omitted))
                self.assertEqual(kept, set(SQLITE_TEST_FILES) if omitted else active)
                path.write_text(json.dumps(original))
                verify_sqlite_inputs(directory, mode, 'amd64')
                for field, wrong in [('goarch', 'arm64'), ('goos', 'linux'), ('mode', 'race'),
                                     ('production_sha256', '0' * 64), ('tests', {})]:
                    path.write_text(json.dumps({**original, field: wrong}))
                    with self.subTest(mode=mode, field=field), self.assertRaises(ValueError):
                        verify_sqlite_inputs(directory, mode, 'amd64')

    def test_all_new_artifact_owners_use_the_same_pinned_upload_with_an_adjacent_receipt(self):
        import re

        workflow = (Path(__file__).resolve().parents[2] / '.github/workflows/ci.yml').read_text()
        uploads = re.findall(r'uses: actions/upload-artifact@([0-9a-f]+)', workflow)
        self.assertEqual(len(set(uploads)), 1)
        self.assertRegex(uploads[0], r'^[0-9a-f]{40}$')
        blocks = workflow.split('      - name: Publish platform obligation evidence')[1:]
        self.assertEqual(len(blocks), 5)
        for block in blocks:
            step, following = block.split('      - name: ', 1)
            self.assertIn('        id: platform_upload', step)
            self.assertIn('actions/upload-artifact@' + uploads[0], step)
            self.assertTrue(
                following.startswith(
                    'Platform artifact ${{ steps.platform_upload.outputs.artifact-id }} ${{ steps.platform_upload.outputs.artifact-digest }}'
                )
            )

    def test_actual_manifest_has_one_owner_per_selected_child(self):
        for profile, count in [('pr', 4), ('native', 5), ('full', 8)]:
            self.assertEqual(len(contracts(profile)), count)
            self.assertFalse(producers(profile).keys() & expected_jobs(profile).keys())
        for mode in ('normal', 'race', 'cgo0'):
            rows = manifest('darwin-generated-native', mode)
            self.assertEqual(len(rows), len(GENERATED))
            actual = Counter(test for row in rows for test in row['tests'])
            self.assertTrue(all(count == 1 for count in actual.values()))
            for root, children in [
                ('TestGeneratedFirstAccountParentCustom', CUSTOM),
                ('TestGeneratedFirstAccountParentDefault', ['create_and_reopen', 'invalid_profile']),
            ]:
                self.assertEqual(
                    {t for t in actual if t.startswith(root + '/')}, {root + '/' + c for c in children}
                )
            self.assertEqual(13, len(CUSTOM))
            self.assertTrue(all(row['package'] == CONSUMER for row in rows))
        intel = {row['package']: row['tests'] for row in manifest('intel-compatibility', 'normal')}
        module = 'github.com/progresshans/godj/'
        self.assertEqual(set(intel), {module + package for package in (
            'conformance/runserverproduct', 'db/sqlite', 'internal/projectcheck',
            'internal/projectgenerate', 'internal/projectscaffold',
        )})
        self.assertIn('TestDevelopmentComponentTextReplacement', intel[module + 'internal/projectcheck'])
        with self.assertRaises(ValueError):
            manifest('intel-compatibility', 'race')

    def test_darwin_boundary_owners_cover_the_standalone_manifest_once(self):
        import darwin_boundary as boundary
        complete = boundary.required('standalone', 'race')
        check, reload = boundary.required('project-check', 'race'), boundary.required('reload', 'race')
        self.assertCountEqual(check+reload, complete)
        self.assertFalse(set(check)&set(reload))
        self.assertEqual({v.split('|')[0] for v in reload}, boundary.RELOAD_PACKAGES)
        self.assertEqual(complete, boundary.required('standalone', 'cgo0'))
        self.assertEqual(check, boundary.required('project-check', 'normal'))
        self.assertEqual([line for line in reload if not line.startswith(boundary.SQLITE + '|')],
                         boundary.required('reload', 'normal'))
        self.assertCountEqual(check + boundary.required('reload', 'normal'),
                              boundary.required('standalone', 'normal'))
        with self.assertRaises(ValueError):
            boundary.required('reload', 'unknown')
        generate = boundary.MODULE + "internal/projectgenerate|"
        for name in (
            "TestCanceledCandidateCommandStopsPrivateWorkspaceWriters",
            "TestCheckRejectsFinalAndAncestorSymlinksWithoutReadingOutside/final_file",
            "TestCheckRejectsFinalAndAncestorSymlinksWithoutReadingOutside/ancestor_directory",
            "TestExternalAppChangeDuringVerificationPreservesLastGoodHost",
            "TestSourceNamespaceAuditRejectsUnsafeAndOversizedProductionSource/symlink",
            "TestSourceNamespaceAuditRejectsUnsafeAndOversizedProductionSource/per-file_cap",
        ):
            self.assertIn(generate + name, reload)
        self.assertIn(boundary.MODULE + "internal/projectcheck|TestDevelopmentLiteralPathsAreIndependentOfBuildWorkspace", check)
        self.assertIn(boundary.MODULE + "internal/projectcheck|TestMessageCatalogDirectoryPublication", check)
        self.assertIn('github.com/progresshans/godj/internal/projectcheck|TestDevelopmentComponentTextReplacement', check)
        self.assertIn(
            boundary.MODULE + "internal/projectcheck|TestDevelopmentViewsDropUnreferencedComponentsAfterDiscovery",
            check,
        )
        module_clone = boundary.MODULE + "internal/projectcheck|TestPrivateModuleCacheClonesPinnedSources"
        for case in ("verified", "cold", "cache_off", "replaced", "conflicting_sums", "proxy_boundaries",
                     "partial", "no_lock", "canceled", "wrong_sum",
                     "changed_extraction", "linked_source", "damaged_archive"):
            self.assertIn(module_clone + "/" + case, check)
        self.assertIn(boundary.MODULE + "internal/projectgenerate|TestCandidateWorkspaceSeedsOnlyVerifiedCompileInputs", reload)

    def test_intel_lifecycle_has_a_distinct_owner_from_reference_producers(self):
        from native_suites import INTEL_ROOTS, SERVER
        from runserver_tests import SPECIAL, plan

        roots = [*SPECIAL.values(), 'TestOrdinary', 'TestPostgres', *INTEL_ROOTS.values()]
        required = [SERVER + '|TestOrdinary']
        pg = [SERVER + '|TestPostgres']
        report = plan(roots, required, pg, 'baseline')
        self.assertEqual(set(report['delegated_native_roots']), set(INTEL_ROOTS.values()))
        self.assertFalse(set(report['batches']['runtime']['roots']) & set(INTEL_ROOTS.values()))
        for wrong in (roots[:-1], roots):
            with self.assertRaises(ValueError):
                plan(wrong, required + [SERVER + '|' + INTEL_ROOTS['normal']], pg)

    def test_native_stream_rejects_omitted_extra_skipped_duplicated_truncated_or_misowned_tests(self):
        with tempfile.TemporaryDirectory() as tmp:
            log = Path(tmp) / 'events.json'

            def check(seq):
                log.write_text(
                    ''.join(json.dumps({'Action': a, 'Package': p, 'Test': t}) + '\n' for a, p, t in seq)
                )
                strict_events(log, 'p', ['TestA', 'TestA/child'])

            good = [
                ('start', 'p', ''),
                ('run', 'p', 'TestA'),
                ('run', 'p', 'TestA/child'),
                ('pass', 'p', 'TestA/child'),
                ('pass', 'p', 'TestA'),
                ('pass', 'p', ''),
            ]
            check(good)
            for seq in (
                good[:-1],
                good[1:],
                good[:2] + good[4:],
                good[:3] + [('skip', 'p', 'TestA/child')] + good[4:],
                good[:3] + [('fail', 'p', 'TestA/child')] + good[4:],
                good[:4] + good[2:],
                good[:2] + [('run', 'p', 'TestExtra')] + good[2:],
                [(a, 'wrong', t) for a, _, t in good],
            ):
                with self.subTest(seq=seq), self.assertRaises(ValueError):
                    check(seq)

    def test_split_test2json_output_preserves_the_original_sdk_line(self):
        with tempfile.TemporaryDirectory() as tmp:
            log = Path(tmp) / 'events'
            chunks = [
                ('TestSDK', '  receipt {"a":'),
                ('TestOther', 'irrelevant\n'),
                ('TestSDK', '"two words"}\nnext'),
                ('TestSDK', ' line\n'),
            ]
            log.write_text(
                ''.join(
                    json.dumps({'Action': 'output', 'Test': test, 'Output': part}) + '\n'
                    for test, part in chunks
                )
            )
            self.assertEqual(outputs(log, 'TestSDK'), ['receipt {"a":"two words"}', 'next line'])

    def test_generated_module_allows_only_named_packages_with_no_test_files(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / 'events'

            def event(action, p, **extra):
                return dict(Action=action, Package='m/' + p, **extra)

            test = [
                event('start', 'p'),
                event('run', 'p', Test='TestA'),
                event('pass', 'p', Test='TestA'),
                event('pass', 'p'),
            ]
            empty = [
                event('start', 'lib'),
                event('output', 'lib', Output='?   m/lib [no test files]\n'),
                event('skip', 'lib'),
            ]

            def check(seq):
                path.write_text(''.join(json.dumps(e) + '\n' for e in seq))
                verify_module(path, 'm', 'p', ['TestA'], ['lib'])

            check(test + empty)
            for invalid in (
                test,
                test + empty[:-1],
                test + empty + [empty[-1]],
                test + [empty[0], event('output', 'lib', Output='skipped'), empty[2]],
                [test[0], test[1], event('skip', 'p', Test='TestA'), test[3]] + empty,
            ):
                with self.assertRaises(ValueError):
                    check(invalid)

    def test_actual_binary_metadata_is_required(self):
        good = {
            'Settings': [
                {'Key': k, 'Value': v}
                for k, v in [('GOOS', 'darwin'), ('GOARCH', 'arm64'), ('CGO_ENABLED', '1'), ('-race', 'true')]
            ]
        }
        build_coordinate(good, 'darwin', 'arm64', 'race')
        for coord in [
            ('linux', 'arm64', 'race'),
            ('darwin', 'amd64', 'race'),
            ('darwin', 'arm64', 'cgo0'),
            ('darwin', 'arm64', 'normal'),
        ]:
            with self.assertRaises(ValueError):
                build_coordinate(good, *coord)

    def test_native_identity_rejects_each_mutation_of_a_verified_artifact(self):
        source = {'event_head': 'a' * 40, 'checkout': 'b' * 40, 'tree': 'c' * 40, 'run_attempt': '2'}
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            identity = generated_fixture(directory, source)

            def check():
                verify(directory, 'darwin-generated-native', 'normal', source)

            check()
            for key, value in (
                ('validation_contract', 'old'),
                ('source.tree', 'd' * 40),
                ('source.run_attempt', '1'),
                ('manifest', identity['manifest'][:-1]),
                ('child_tests', {}),
                ('module_tests', {}),
            ):
                changed = deepcopy(identity)
                if key.startswith('source.'):
                    changed['source'][key.split('.')[1]] = value
                else:
                    changed[key] = value
                (directory / 'native.json').write_text(json.dumps(changed))
                with (
                    self.subTest(key=key),
                    self.assertRaisesRegex(
                        ValueError, r'^native identity differs: ' + key.replace('.', r'\.') + '$'
                    ),
                ):
                    check()

    def test_first_account_observer_requires_distinct_processes_and_public_calls(self):
        from native_evidence import verify_first_account_observer

        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            identity = generated_fixture(directory, {'tree': 'a', 'run_attempt': '1'})
            index, row = next(
                (i, r) for i, r in enumerate(identity['manifest']) if r['tests'][0].endswith('ParentDefault')
            )
            log = directory / f'batch-{index}.json'
            original = log.read_text()
            coordinate = 'goos=darwin goarch=arm64 cgo=1 race=false'
            verify_first_account_observer(log, row['tests'], coordinate)
            for old, new, error in [
                ('action=inspect pid=3 ', 'action=inspect pid=2 ', 'wrong or reused'),
                ('GODJ_FIRST_ACCOUNT_PUBLIC elapsed_us', 'OTHER elapsed_us', 'incomplete first-account'),
                ('action=init', 'action=inspect', 'incomplete first-account'),
                ('cgo=1 race=false', 'cgo=0 race=false', 'build coordinate differs'),
            ]:
                self.assertIn(old, original)
                log.write_text(original.replace(old, new, 1))
                with self.subTest(old=old), self.assertRaisesRegex(ValueError, error):
                    verify_first_account_observer(log, row['tests'], coordinate)

    def test_native_producer_set_cannot_be_empty(self):
        source = {'run_attempt': '1'}
        data = {'source': source, 'profile': 'pr', 'repository_id': 1, 'producers': {}}
        with self.assertRaises(ValueError):
            validated_producers(data, source, 1, 'pr', expected_jobs('pr'))

    def test_main_package_requires_its_linked_test_entry_even_with_the_original_module_path(self):
        package = 'm/cmd/cli'
        expected = {package: 'main-test'}
        item = dict(
            path=package,
            sha256='b' * 64,
            goos='darwin',
            goarch='amd64',
            cgo='0',
            race=False,
            cpu=ARCHES['amd64'],
            test_main={'source': '_testmain.go', 'calls': 'testing.MainStart'},
        )

        def check(record):
            verify_target({'inventory': expected, 'linked': {package: record}}, 'amd64', expected)

        check(item)
        check({**item, 'path': package + '.test'})
        for wrong in (
            {k: v for k, v in item.items() if k != 'test_main'},
            {**item, 'path': 'other/cli'},
            {**item, 'test_main': {'source': 'main.go', 'calls': 'testing.MainStart'}},
        ):
            with self.assertRaises(ValueError):
                check(wrong)

    def test_cross_compile_requires_target_specific_packages_and_real_link_output(self):
        expected = {'a/p': 'test', 'b/p': 'test', 'lib': 'build'}

        def item(p):
            return dict(
                path=p + '.test',
                sha256='a' * 64,
                goos='darwin',
                goarch='amd64',
                cgo='0',
                race=False,
                cpu=ARCHES['amd64'],
            )

        linked = {'a/p': item('a/p'), 'b/p': item('b/p'), 'lib': None}
        good = {'inventory': expected, 'linked': linked}
        verify_target(good, 'amd64', expected)
        for bad in (
            {'a/p': None},
            {'lib': item('lib')},
            {'b/p': item('a/p')},
            {'b/p': {**item('b/p'), 'cgo': '1'}},
            {'b/p': {**item('b/p'), 'cpu': ARCHES['arm64']}},
            {'b/p': {**item('b/p'), 'sha256': 'bad'}},
        ):
            with self.assertRaises(ValueError):
                verify_target({**good, 'linked': {**linked, **bad}}, 'amd64', expected)
        with self.assertRaises(ValueError):
            verify_target(good, 'arm64', expected)
        with self.assertRaises(ValueError):
            verify_target(good, 'amd64', {'a/p': 'test'})
