"""Select native CI coverage for the checked-out GitHub event."""
from pathlib import PurePosixPath
import os
import re
import subprocess


PLATFORMS = (
    ('ubuntu-24.04', 'linux', 'amd64'),
    ('ubuntu-24.04-arm', 'linux', 'arm64'),
    ('macos-15-intel', 'darwin', 'amd64'),
    ('macos-26', 'darwin', 'arm64'),
)
CONTRACT = 'platform-obligations-v6'
MODES = ('normal', 'race', 'cgo0')
PROFILES = ('pr', 'native', 'full')
NATIVE_STEP_MINUTES = {'amd64': 35, 'arm64': 80}

# Package budgets belong to their actual platform. Preserve the allowances
# for both sequential cold project flows and for the independent CLI suites.
PROJECT_BUDGETS = {
    'ubuntu-24.04': ('35m', 25, (65, 75, 65), '30m', '30m', 75),
    'ubuntu-24.04-arm': ('20m', 25, (60, 70, 60), '30m', '30m', 75),
    'macos-26': ('20m', 40, (95, 105, 95), '35m', '30m', 80),
}


# Changes to the selector and its native execution owners must exercise
# the largest matrix before they become the basis for future PRs.
PLATFORM_INPUTS = {
    'go.mod', 'go.sum', '.github/workflows/ci.yml',
    'scripts/ci/platform_policy.py', 'scripts/ci/workflow.py',
    'scripts/ci/darwin-native-required.txt', 'scripts/ci/darwin-native.sh',
    'scripts/ci/darwin_boundary.py', 'scripts/ci/darwin_compile.py',
    'scripts/ci/native_receipts.py', 'scripts/ci/native_suites.py',
    'scripts/ci/native_evidence.py', 'scripts/ci/project_reference.py',
}


def build_constraints(paths, revisions):
    # Inspect committed blobs, including removed files and old build tags.
    # One grep per plan avoids checking out the base or reading generated Go
    # files into Python. Git separates paths (which can contain newlines) with NUL.
    pattern = '^(\ufeff)?[[:space:]]*//(go:build|[[:space:]]*\\+build)[[:space:]]'
    proc = subprocess.run(
        ['git', 'grep', '--no-color', '--no-textconv', '--full-name', '-H',
         '--no-line-number', '--no-column', '-azE', '-e', pattern, *revisions, '--', '*.go'],
        stdout=subprocess.PIPE,
    )
    if proc.returncode == 1:  # No matching directives.
        return
    proc.check_returncode()
    start = 0
    while start < len(proc.stdout):
        separator = proc.stdout.index(b'\0', start)
        end = proc.stdout.index(b'\n', separator)
        path = os.fsdecode(proc.stdout[start:separator].split(b':', 1)[1])
        if path in paths:
            yield proc.stdout[separator + 1:end].decode('utf-8-sig').strip()
        start = end + 1


def pr_profile(paths, revisions=('HEAD',)):
    paths = set(paths)
    profile = 'pr'
    for path in paths:
        name = PurePosixPath(path).name
        if (path in PLATFORM_INPUTS or name.endswith('_darwin.go')
                or '_darwin_' in name and name.endswith('.go')):
            return 'full'
        if (name.endswith(('_unix.go', '_unix_test.go')) or
                path.startswith(('internal/projectscaffold/templates/', 'internal/projectscaffold/app_templates/'))):
            profile = 'native'

    if any(path.endswith('.go') for path in paths):
        for directive in build_constraints(paths, revisions):
            # Recognize only simple, shared OS guards. A more specific or
            # ambiguous Darwin expression must never select less coverage.
            if not re.search(r'\b(?:darwin|unix)\b|!\s*linux\b', directive):
                continue
            if not re.fullmatch(
                r'//(?:go:build\s+(?:unix|darwin\s*\|\|\s*linux|linux\s*\|\|\s*darwin)'
                r'|\s*\+build\s+(?:unix|darwin\s+linux|linux\s+darwin))', directive
            ):
                return 'full'
            profile = 'native'
    return profile


def event_profile():
    event = os.environ['GITHUB_EVENT_NAME']
    if event in ('push', 'workflow_dispatch'):
        return 'full'
    if event != 'pull_request':
        raise ValueError('unsupported CI event: ' + event)

    def git(*args):
        return subprocess.check_output(['git', *args])

    if (git('rev-parse', 'HEAD^1').decode().strip() != os.environ['GODJ_BASE_SHA']
            or git('rev-parse', 'HEAD^2').decode().strip() != os.environ['GODJ_SOURCE_HEAD']):
        raise ValueError('PR checkout parents differ from the event base and head')
    paths = git('diff', '--name-only', '--no-renames', '-z', 'HEAD^1', 'HEAD')
    changed = {os.fsdecode(path) for path in paths.split(b'\0') if path}
    return pr_profile(changed, revisions=('HEAD^1', 'HEAD'))


def product_coordinates(profile):
    if profile not in PROFILES:
        raise ValueError('unknown validation profile: ' + repr(profile))
    return [(runner, system, arch, mode) for runner, system, arch in PLATFORMS for mode in MODES
            if system == 'linux' or arch == 'arm64' and (profile != 'pr' or mode == 'normal')]


def product_matrix(profile):
    rows = []
    for runner, system, arch, mode in product_coordinates(profile):
        cmd, flow, project, operator, target, commands = PROJECT_BUDGETS[runner]
        boundaries = system == 'darwin' and profile != 'pr'
        rows.append({'platform': {'runs_on': runner, 'expected_goos': system, 'expected_goarch': arch,
                                  'cmd_test_timeout': cmd, 'flow_test_timeout': f'{flow}m', 'fixed_module_timeout': f'{flow}m',
                                  'operator_timeout': operator, 'target_timeout': target,
                                  'project_minutes': project[MODES.index(mode)], 'command_minutes': commands,
                                  'native_boundaries': boundaries, 'native_minutes': NATIVE_STEP_MINUTES[arch],
                                  'reload_minutes': 65 + (NATIVE_STEP_MINUTES[arch] if boundaries else 0)},
                     'mode': mode})
    return {'include': rows}

def intel_matrix(profile):
    if profile not in PROFILES:
        raise ValueError('unknown validation profile')
    return {'include': [{'mode': mode} for mode in (('normal',) if profile == 'pr' else ('normal','cgo0'))]}
