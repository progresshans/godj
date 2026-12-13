import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

from postgres_shards import (
    account_database_pairs, audit_database_owners, verify_account_backends, ACCOUNT_CONSUMER_ROOTS, ALL_PACKAGES, CONSUMERS, FRAMEWORK, HELPDESK_POSTGRES_ROOTS, MODULE, POSTGRES,
    PROCESSES, PROFILE_CONSUMER_ROOTS, RACE_PARTITIONS, THROUGH_CONSUMER_ROOTS, ISOLATED_ACCOUNT_CONSUMER_OWNERS, WRITE_CONSUMER_ROOTS, audit, matches, matrix, partitions,
    plan, required_entries,
)


class PostgreSQLPartitionTests(unittest.TestCase):
    def setUp(self):
        self.root = Path(__file__).resolve().parents[2]
        self.path = self.root / 'scripts/ci/postgres-core-required.txt'
        self.required = required_entries(self.path)

    def test_current_required_tests_have_exactly_one_owner_in_each_mode(self):
        result = audit(self.required)
        self.assertEqual(len(self.required), result['required_tests'])
        self.assertEqual(58, result['core_coordinates'])
        for mode in ('normal', 'cgo0'):
            self.assert_nonconsumer_core(mode, self.required)
            self.assertEqual(list((*FRAMEWORK, *POSTGRES, *PROCESSES)), plan(mode, 'core', self.required)['packages'])
        for mode in ('normal', 'race', 'cgo0'):
            seen = set()
            for shard, packages in partitions(mode).items():
                result = plan(mode, shard, self.required)
                self.assertEqual(list(packages), result['packages'])
                self.assertFalse(seen.intersection(result['required']))
                seen.update(result['required'])
            self.assertEqual(set(self.required), seen)
            self.assertEqual(set(ALL_PACKAGES), {package for values in partitions(mode).values() for package in values})

    def test_s3_service_owns_each_required_operation_on_every_mode(self):
        # The portable root also succeeds without a server. Only the service
        # shard can prove that the required operations actually ran.
        root = MODULE + 'storage/s3|TestS3LiveServer'
        required = {root, *(root + '/' + name for name in (
            'conditional_publication', 'large_conditional_publication',
            'versioned_reader', 'unversioned_reader', 'signed_download',
            'rejected_credentials', 'lost_publication_response',
        ))}
        for mode in ('normal', 'race', 'cgo0'):
            with self.subTest(mode=mode):
                core = plan(mode, 'core', self.required)
                self.assertIn('./storage/s3', core['packages'])
                self.assertFalse(required.difference(core['required']))
                for shard in partitions(mode):
                    if shard != 'core':
                        self.assertFalse(required.intersection(plan(mode, shard, self.required)['required']))

    def assert_nonconsumer_core(self, mode, required):
        expected = [entry for entry in required if entry.partition('|')[0] != MODULE + 'codegen/consumertest']
        self.assertEqual(expected, plan(mode, 'core', required)['required'])

    def test_account_backends_have_one_live_owner_and_pair_for_every_leaf(self):
        linux = set((self.root / 'scripts/ci/relation-required.txt').read_text().splitlines())
        pg = set(self.required)
        pairs = account_database_pairs()
        audit_database_owners(pg, linux, pairs)
        self.assertEqual(63, len(pairs))
        first_account = {key.rsplit('/', 2)[-2] for key in pairs if '|TestGeneratedFirstAccountUsesRequiredProfiles/' in key}
        self.assertEqual(first_account, {'default', 'custom', 'custom_normalized', 'custom_without_last_login',
                                         'custom_form_normalized', 'custom_short_login', 'custom_text_login'})
        first = next(iter(pairs))
        sqlite = pairs[first]
        for p, l, m in [(pg-{first},linux,pairs), (pg,linux-{sqlite},pairs), (pg|{sqlite},linux,pairs),
                        (pg,linux,{k:v for k,v in pairs.items() if k!=first})]:
            with self.subTest(first=first), self.assertRaises(ValueError):
                audit_database_owners(p, l, m)
        for mode in ('normal','race','cgo0'):
            all_roots = [r for part in partitions(mode) for r in plan(mode,part,self.required)['account_postgres_roots']]
            self.assertEqual(len(all_roots), 18)
            self.assertCountEqual(all_roots, {e.partition('|')[2].split('/')[0] for e in pairs})

    def test_postgres_account_evidence_rejects_missing_duplicate_or_sqlite_execution(self):
        required = next(key for key in account_database_pairs() if '|TestGeneratedFirstAccountUsesRequiredProfiles/' in key)
        package, _, name = required.partition('|')
        roots = [name.split('/')[0]]
        with tempfile.TemporaryDirectory() as directory:
            log=Path(directory)/'events.json'
            def check(actions):
                log.write_text(''.join(json.dumps({'Package':package,'Action':action,'Test':test})+'\n' for action,test in actions))
                verify_account_backends(log,[required],roots)
            good=[('run',name),('pass',name)]
            check(good)
            for bad in (good[:1],good+good,good+[('run',name.replace('/postgres','/sqlite'))], [('run',name),('skip',name)]):
                with self.subTest(bad=bad), self.assertRaises(ValueError):
                    check(bad)

    def test_new_child_sentinel_inherits_its_real_package_owner(self):
        for package, owner in (('examples/helpdesk', 'core'), ('forms', 'core'), ('forms/model', 'core'), ('orm', 'core'),
                               ('conformance/systemstate/product', 'core-processes'),
                               ('conformance/postgresproduct/newproduct', 'core-processes')):
            entry = MODULE + package + '|TestNewCapability/required_child'
            required = [*self.required, entry]
            audit(required)
            for mode in ('normal', 'race', 'cgo0'):
                expected_owner = owner if mode == 'race' or package == 'codegen/consumertest' else 'core'
                for shard in partitions(mode):
                    self.assertEqual(shard == expected_owner, entry in plan(mode, shard, required)['required'])
        self.assertFalse(matches(MODULE + 'conformance/postgresproducthelper', './conformance/postgresproduct/...'))

    def test_helpdesk_postgres_root_and_children_have_a_separate_race_owner(self):
        root = 'TestPublicHelpdeskPostgresConsumerAndPermissionMaintenance'
        for package, test, owner in (
            ('examples/helpdesk', root + '/new_capability/deep_child', 'core-helpdesk-postgres'),
            ('examples/helpdesk', 'TestSelectedAccountHelpdeskPostgresScopeLifecycle/new_capability', 'core-helpdesk-postgres'),
            ('examples/helpdesk', 'TestSelectedAccountHelpdeskPostgresScopeLifecycleExtra/new_child', 'core'),
            ('examples/helpdesk', root + 'Extra/new_child', 'core'),
            ('examples/article', root + 'Extra/another_package', 'core'),
        ):
            entry = MODULE + package + '|' + test
            required = [*self.required, entry]
            with self.subTest(entry=entry):
                audit(required)
                for shard in RACE_PARTITIONS:
                    self.assertEqual(shard == owner, entry in plan('race', shard, required)['required'])
                for mode in ('normal', 'cgo0'):
                    self.assert_nonconsumer_core(mode, required)
        postgres = MODULE + 'examples/helpdesk|' + root
        selected = plan('race', 'core-helpdesk-postgres', self.required)
        self.assertEqual(['./examples/helpdesk'], selected['packages'])
        self.assertEqual([entry for entry in self.required
                          if entry.partition('|')[0] == MODULE + 'examples/helpdesk'
                          and entry.partition('|')[2].split('/')[0] in HELPDESK_POSTGRES_ROOTS],
                         selected['required'])
        self.assertIn(postgres, selected['required'])
        self.assertNotIn(postgres, plan('race', 'core', self.required)['required'])
        with self.assertRaises(ValueError):
            audit([entry for entry in self.required if entry not in selected['required']])

    def test_native_postgres_partitions_keep_whole_roots_and_future_children(self):
        prefix = MODULE + 'db/postgres|'
        added = [prefix + 'TestFutureNativeBoundary/only_child/deep_check',
                 prefix + 'TestFutureNativeBoundary/another_child',
                 prefix + 'TestFutureNativeBoundaryExtra']
        required = [*self.required, *added]
        audit(required)
        native = {entry for entry in required if entry.startswith(prefix)}
        owners = {}
        root_sets = []
        for shard in ('core-postgres-1', 'core-postgres-2'):
            selected = plan('race', shard, required)
            self.assertEqual(['./db/postgres'], selected['packages'])
            self.assertEqual(set(selected['required']), set(plan('race', shard, list(reversed(required)))['required']))
            roots = {entry.partition('|')[2].split('/')[0] for entry in selected['required']}
            root_sets.append(roots)
            for entry in selected['required']:
                self.assertNotIn(entry, owners)
                owners[entry] = shard
            for root in roots:
                self.assertEqual({entry for entry in native if entry.partition('|')[2].split('/')[0] == root},
                                 {entry for entry in selected['required'] if entry.partition('|')[2].split('/')[0] == root})
        self.assertEqual(native, set(owners))
        self.assertFalse(root_sets[0] & root_sets[1])
        self.assertLessEqual(abs(len(root_sets[0]) - len(root_sets[1])), 1)
        self.assertEqual(owners[added[0]], owners[added[1]])
        self.assertNotIn('./db/postgres', plan('race', 'core', required)['packages'])
        self.assertFalse(native.intersection(plan('race', 'core', required)['required']))
        for mode in ('normal', 'cgo0'):
            self.assert_nonconsumer_core(mode, required)
        with self.assertRaises(ValueError):
            plan('normal', 'core-postgres-1', required)

    def test_native_credential_suite_keeps_its_package_deadline_when_ownership_moves(self):
        prefix = MODULE + 'db/postgres|'
        credential = prefix + 'TestPostgresAccountCredentialStore/future_child'
        similar = prefix + 'TestPostgresAccountCredentialStoreExtra/quick'
        for required, owner in (([credential, similar], 'core-postgres-2'),
                                ([credential, similar, prefix + 'TestAnotherNativeBoundary'], 'core-postgres-1')):
            for shard in ('core-postgres-1', 'core-postgres-2'):
                with self.subTest(owner=owner, shard=shard):
                    selected = plan('race', shard, required)
                    self.assertEqual(shard == owner, credential in selected['required'])
                    self.assertEqual('30m' if shard == owner else '18m', selected['test_timeout'])

    def test_read_consumer_partitions_keep_whole_roots_and_future_children(self):
        prefix = MODULE + 'codegen/consumertest|'
        added = [prefix + 'TestFutureReadBoundary/only_child/deep_check',
                 prefix + 'TestFutureReadBoundary/another_child',
                 prefix + 'TestFutureReadBoundaryExtra']
        required = [*self.required, *added]
        audit(required)
        account_roots = (ACCOUNT_CONSUMER_ROOTS | THROUGH_CONSUMER_ROOTS | PROFILE_CONSUMER_ROOTS
                         | set(ISOLATED_ACCOUNT_CONSUMER_OWNERS) | WRITE_CONSUMER_ROOTS)
        expected = {entry for entry in required if entry.startswith(prefix)
                    and entry.partition('|')[2].split('/')[0] not in account_roots}
        for mode in ('normal', 'race', 'cgo0'):
            owners, root_sets = {}, []
            for shard in ('core-consumers', 'core-consumers-2'):
                selected = plan(mode, shard, required)
                self.assertEqual(['./codegen/consumertest'], selected['packages'])
                self.assertEqual(set(selected['required']), set(plan(mode, shard, list(reversed(required)))['required']))
                roots = {entry.partition('|')[2].split('/')[0] for entry in selected['required']}
                root_sets.append(roots)
                for entry in selected['required']:
                    self.assertNotIn(entry, owners)
                    owners[entry] = shard
                for root in roots:
                    self.assertEqual({entry for entry in expected if entry.partition('|')[2].split('/')[0] == root},
                                     {entry for entry in selected['required'] if entry.partition('|')[2].split('/')[0] == root})
            self.assertEqual(expected, set(owners))
            self.assertFalse(root_sets[0] & root_sets[1])
            self.assertLessEqual(abs(len(root_sets[0]) - len(root_sets[1])), 1)
            self.assertEqual(owners[added[0]], owners[added[1]])

    def test_cross_package_root_collision_cannot_reselect_a_partitioned_consumer(self):
        root = 'TestPublicHelpdeskPostgresConsumerAndPermissionMaintenance'
        entry = MODULE + 'examples/article|' + root + '/same_name_in_another_package'
        required = [*self.required, entry]
        self.assertIn(entry, plan('race', 'core', required)['required'])
        self.assertNotIn(entry, plan('race', 'core-helpdesk-postgres', required)['required'])
        with self.assertRaisesRegex(ValueError, 'test selector reaches another partition'):
            audit(required)

    def test_generated_write_roots_keep_all_children_and_read_roots_separate(self):
        for root in WRITE_CONSUMER_ROOTS:
            entry = MODULE + 'codegen/consumertest|' + root + '/new_child/deep_failure'
            required = [*self.required, entry]
            audit(required)
            for mode in ('normal', 'race', 'cgo0'):
                for shard in partitions(mode):
                    self.assertEqual(shard == 'core-consumer-writes', entry in plan(mode, shard, required)['required'])
        read = MODULE + 'codegen/consumertest|TestGeneratedNamedAnnotations/scalars'
        if read not in self.required:
            required = [*self.required, read]
        else:
            required = self.required
        for mode in ('normal', 'race', 'cgo0'):
            self.assertEqual(1, sum(read in plan(mode, shard, required)['required']
                                    for shard in ('core-consumers', 'core-consumers-2')))
            self.assertNotIn(read, plan(mode, 'core-consumer-writes', required)['required'])

    def test_selected_account_reset_keeps_every_variant_in_its_own_partition(self):
        root = MODULE + 'codegen/consumertest|TestGeneratedAccountResetUsesSelectedModels'
        expected = [entry for entry in self.required if entry == root or entry.startswith(root + '/')]
        self.assertTrue(expected)
        self.assertIn(root + '/custom_renamed_key_email', expected)
        self.assertIn(root + '/custom_without_last_login', expected)
        self.assertIn(root + '/custom_without_email', expected)
        for mode in ('normal', 'race', 'cgo0'):
            for shard in partitions(mode):
                selected = plan(mode, shard, self.required)['required']
                if shard == 'core-account-reset':
                    self.assertEqual(expected, selected)
                else:
                    self.assertFalse(set(expected) & set(selected))

    def test_account_input_bindings_and_management_keep_complete_roots(self):
        variants = ('default', 'custom', 'custom_normalized', 'custom_without_last_login',
                    'custom_form_normalized', 'custom_short_login', 'custom_text_login')
        roots = (
            ('TestGeneratedAccountBindingsUseDefaultAndIndependentCustomModels', 'core-account-consumers', variants),
            ('TestGeneratedAccountCreationInputPolicy', 'core-account-consumers', ('default', 'renamed')),
            ('TestGeneratedFirstAccountUsesRequiredProfiles', 'core-account-management', variants),
        )
        by_owner = {}
        for name, owner, variants in roots:
            root = MODULE + 'codegen/consumertest|' + name
            expected = [entry for entry in self.required if entry == root or entry.startswith(root + '/')]
            self.assertTrue(expected)
            for variant in variants:
                pg = root + '/' + variant + '/postgres'
                sqlite = root + '/' + variant + '/sqlite'
                self.assertIn(pg, expected)
                self.assertEqual(account_database_pairs()[pg], sqlite)
                self.assertNotIn(sqlite, expected)
            by_owner.setdefault(owner, set()).update(expected)
        for mode in ('normal', 'race', 'cgo0'):
            for shard in partitions(mode):
                selected = set(plan(mode, shard, self.required)['required'])
                for owner, expected in by_owner.items():
                    if shard == owner:
                        self.assertEqual(expected, selected)
                    else:
                        self.assertFalse(expected & selected)

    def test_selected_account_roots_and_future_children_have_their_own_owner_in_each_mode(self):
        isolated_roots = set(ISOLATED_ACCOUNT_CONSUMER_OWNERS)
        self.assertFalse((ACCOUNT_CONSUMER_ROOTS | PROFILE_CONSUMER_ROOTS | isolated_roots) & WRITE_CONSUMER_ROOTS)
        self.assertFalse((ACCOUNT_CONSUMER_ROOTS | PROFILE_CONSUMER_ROOTS) & isolated_roots)
        self.assertFalse(ACCOUNT_CONSUMER_ROOTS & PROFILE_CONSUMER_ROOTS)
        self.assertFalse(THROUGH_CONSUMER_ROOTS & (ACCOUNT_CONSUMER_ROOTS | PROFILE_CONSUMER_ROOTS | isolated_roots | WRITE_CONSUMER_ROOTS))
        for root in ACCOUNT_CONSUMER_ROOTS | PROFILE_CONSUMER_ROOTS | isolated_roots | THROUGH_CONSUMER_ROOTS:
            owner = ISOLATED_ACCOUNT_CONSUMER_OWNERS.get(root, 'core-account-through' if root in THROUGH_CONSUMER_ROOTS else 'core-account-profiles' if root in PROFILE_CONSUMER_ROOTS else 'core-account-consumers')
            prefix = MODULE + 'codegen/consumertest|' + root
            expected = [entry for entry in self.required if entry == prefix or entry.startswith(prefix + '/')]
            self.assertTrue(expected)
            added = prefix + '/future_variant/postgres/required_failure'
            required = [*self.required, added]
            audit(required)
            for mode in ('normal', 'race', 'cgo0'):
                for shard in partitions(mode):
                    selected = plan(mode, shard, required)['required']
                    owned = set(expected + [added]) & set(selected)
                    self.assertEqual(set(expected + [added]) if shard == owner else set(), owned)

    def test_invalid_missing_and_duplicate_manifest_entries_are_rejected(self):
        for entries in ([], [self.required[0], self.required[0]], [MODULE + 'foreign|TestMissing'],
                        [MODULE + 'orm/unregistered|TestForeign'], [MODULE + 'storage|not-a-test'], [MODULE + 'storage|TestBad\tName']):
            with self.subTest(entries=entries), tempfile.TemporaryDirectory() as directory:
                path = Path(directory) / 'required.txt'
                path.write_text('\n'.join(entries) + '\n')
                with self.assertRaises(ValueError):
                    required_entries(path)
        for mode, shard in (('normal', 'core-postgres-1'), ('cgo0', 'core-processes'),
                            ('normal', 'core-helpdesk-postgres'), ('cgo0', 'core-helpdesk-postgres'), ('race', 'missing')):
            with self.subTest(mode=mode, shard=shard), self.assertRaises(ValueError):
                plan(mode, shard, self.required)

    def test_cli_preserves_child_requirements_and_uses_complete_package_lists(self):
        for mode in ('normal', 'race', 'cgo0'):
            for shard in partitions(mode):
                with self.subTest(mode=mode, shard=shard), tempfile.TemporaryDirectory() as directory:
                    command = [sys.executable, 'scripts/ci/postgres_shards.py', '--mode', mode, '--shard', shard,
                               '--required', str(self.path), '--output-dir', directory]
                    result = subprocess.run(command, cwd=self.root, capture_output=True, text=True, timeout=10)
                    self.assertEqual(0, result.returncode, result.stderr)
                    expected = plan(mode, shard, self.required)
                    for name in ('packages', 'required'):
                        self.assertEqual(expected[name], (Path(directory) / (name + '.txt')).read_text().splitlines())
                    metadata = json.loads((Path(directory) / 'plan.json').read_text())
                    self.assertEqual(metadata, json.loads(result.stdout))
                    self.assertEqual(len(expected['required']), metadata['required_tests'])
                    self.assertEqual(expected['test_timeout'], metadata['test_timeout'])

    def test_mode_timings_change_placement_without_owning_membership(self):
        from postgres_shards import ACCOUNT_PART_SECONDS

        hints = {'catalog': (1000, 1, 1), 'through': (1, 1000, 1), 'reset': (1, 1, 1000)}
        with patch.dict(ACCOUNT_PART_SECONDS, hints, clear=True):
            rows = matrix()['include']
            for mode, expensive in [('normal', 'catalog'), ('race', 'through'), ('cgo0', 'reset')]:
                workers = [row['parts'] for row in rows if row['mode'] == mode and row['shard'].startswith('accounts-')]
                self.assertEqual(workers[0][0], 'core-account-' + expensive)
                self.assertCountEqual([part for group in workers for part in group],
                                      [p for p in partitions(mode) if p.startswith('core-account-') and p != 'core-account-management'])

    def test_workflow_runs_every_partition_and_retains_canceled_logs(self):
        workflow = (self.root / '.github/workflows/ci.yml').read_text()
        from workflow import plan_outputs
        outputs = plan_outputs('full')
        product = json.loads(outputs['postgres_matrix'])['include']
        capture = json.loads(outputs['postgres_capture_matrix'])['include']
        self.assertCountEqual([(r['mode'],r['shard']) for r in capture],[('normal','core'),('normal','operator-target')])
        self.assertFalse({(r['mode'],r['shard']) for r in capture} & {(r['mode'],r['shard']) for r in product})
        rows = product + capture
        self.assertCountEqual(rows, matrix()['include'])
        ordinary = next(i for i, row in enumerate(product) if row['mode'] == 'normal')
        self.assertEqual((product[0]['mode'], product[0]['shard']), ('cgo0', 'core'))
        self.assertEqual(
            product[1:ordinary],
            [r for r in product if r['mode'] == 'race'],
        )
        for mode in ('normal', 'race', 'cgo0'):
            scheduled = [row for row in rows if row['mode'] == mode]
            self.assertCountEqual([part for row in scheduled for part in row['parts']], [*partitions(mode), 'operator-target'])
            self.assertEqual(len({row['shard'] for row in scheduled}), len(scheduled))
            for row in scheduled:
                if row['shard'].startswith('accounts-'):
                    self.assertTrue(1 <= len(row['parts']) <= 3)
                    self.assertTrue(all(part.startswith('core-account-') and part != 'core-account-management'
                                        for part in row['parts']))
                else:
                    self.assertEqual(row['parts'], [row['shard']])
        self.assertIn('matrix: ${{ fromJSON(needs.validation-plan.outputs.postgres_matrix) }}', workflow)
        self.assertEqual(workflow.count('run: bash scripts/ci/postgres-product.sh'), 3)
        script = (self.root / 'scripts/ci/postgres-product.sh').read_text()
        self.assertIn('python3 scripts/ci/postgres_shards.py', script)
        for step in ('Publish PostgreSQL test logs and execution plan', 'Publish S3 service build and lifecycle receipts'):
            body = workflow[workflow.index('- name: ' + step):].split('\n      - name:', 1)[0]
            self.assertIn('if: always()', body)
        self.assertIn("matrix.shard == 'core' || (matrix.shard == 'core-consumers' || matrix.shard == 'core-consumers-2')", workflow)
        self.assertIn('test_flags=(-p=1 -timeout="$test_timeout"', script)
        self.assertTrue(FRAMEWORK and CONSUMERS and PROCESSES)

    def test_colocated_accounts_get_distinct_databases_and_diagnostics(self):
        product = (self.root / 'scripts/ci/postgres-product.sh').read_text()
        setup = product.split('operator_target_required_passes=(', 1)[0]
        with tempfile.TemporaryDirectory() as directory:
            databases = []
            for owner in ('core-account-catalog', 'core-account-reset', 'core'):
                private = owner != 'core'
                script = 'docker() { echo "$*"; return "$DOCKER_STATUS"; }\n' + setup
                script += 'printf "%s\\n" "$GODJ_TEST_POSTGRES_URL" "$GODJ_GENERATED_CONSUMER_CAPTURE_DIR"\n'
                env = dict(os.environ, RUNNER_TEMP=directory, MODE='race', PART=owner, POSTGRES_CONTAINER_ID='pinned',
                           POSTGRES_PORT='31415', PRIVATE_DATABASE=str(private).lower(), DOCKER_STATUS='0')
                result = subprocess.run(['bash', '-c', script], env=env, capture_output=True, text=True, check=True)
                lines = result.stdout.splitlines()
                url, diagnostics = lines[-2:]
                database = url.split('/')[-1].split('?')[0]
                databases.append(database)
                self.assertIn('@127.0.0.1:31415/', url)
                self.assertTrue(url.endswith('?sslmode=disable'))
                if private:
                    self.assertEqual(lines[0], 'exec pinned createdb -U postgres -T template0 ' + database)
                    self.assertEqual(Path(diagnostics).parent, Path(directory, 'postgres-parts', owner))
                    env['DOCKER_STATUS'] = '9'
                    failed = subprocess.run(['bash', '-c', script], env=env, capture_output=True, text=True)
                    self.assertEqual(failed.returncode, 9)
                    self.assertNotIn('postgresql://', failed.stdout)
                else:
                    self.assertEqual(database, 'postgres')
                    self.assertEqual(len(lines), 2)
                    self.assertEqual(Path(diagnostics).parent, Path(directory))
            self.assertEqual(len(set(databases)), 3)

    def test_normal_consumers_keep_one_vet_owner_and_cannot_enter_capture_production(self):
        workflow = (self.root / '.github/workflows/ci.yml').read_text()
        product = (self.root / 'scripts/ci/postgres-product.sh').read_text()
        start = product.index('if [ "$mode" != "normal" ]; then')
        end = product.index('if [ "$shard" = "core" ]; then', start)
        dispatch = product[start:end]
        for mode in ('normal', 'race', 'cgo0'):
            for shard in (*partitions(mode), 'operator-target'):
                script = f'mode={mode}\nshard={shard}\npackages=(./example)\n'
                script += 'go() { printf "%s\\n" "$*"; }\n' + dispatch + '\nprintf "capture-owner\\n"\n'
                result = subprocess.run(['bash', '-euo', 'pipefail', '-c', script], capture_output=True, text=True, timeout=5)
                self.assertEqual(0, result.returncode, result.stderr)
                expected = []
                if mode == 'normal':
                    if shard == 'core-consumers':
                        expected = ['vet ./example']
                    elif shard in ('core', 'operator-target'):
                        expected = ['capture-owner']
                self.assertEqual(expected, result.stdout.splitlines())
        capture = workflow[workflow.index('      - name: Package current PostgreSQL capture'):].split('\n      - name:', 1)[0]
        self.assertIn("if: matrix.mode == 'normal' && (matrix.shard == 'core' || matrix.shard == 'operator-target')", capture)


if __name__ == '__main__':
    unittest.main()
