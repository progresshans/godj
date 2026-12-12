#!/usr/bin/env python3
"""Check local Markdown link destinations without traversing historical docs."""
from pathlib import Path
import re
import subprocess
from urllib.parse import unquote, urlsplit


root = Path(__file__).resolve().parents[1]
# Preserve remote paths such as https://example.org/home/user. Local evidence
# can also be quoted as a shell command, a file URI or a Markdown link.
remote_url = re.compile(r"""https?://[^\s`<>"'()]+""", re.IGNORECASE)
private_evidence = re.compile(
    r"(?<![\w/])(?:file:/|~/|/Users/|/home/|(?:/private)?/var/folders/|(?:/private)?/tmp/|[A-Z]:/Users/|godj-verification/)",
    re.IGNORECASE,
)
names = subprocess.check_output(['git', 'ls-files', '-z', '--cached', '--others', '--exclude-standard', '--', '*.md'], cwd=root).decode().split('\0')
failures = []
count = 0
for name in sorted(set(names) - {''}):
    path = root / name
    if not path.is_file():
        continue  # A tracked deletion is not a present document.
    count += 1
    source = path.read_text()
    if name == 'docs/status/TEST_EVIDENCE.md':
        for number, line in enumerate(source.splitlines(), 1):
            local = unquote(remote_url.sub(" ", line)).replace("\\", "/")
            if private_evidence.search(local):
                failures.append(f'{name}:{number}: reference a repository file or CI run, not a private archive')
    prose = re.sub(r'(?ms)^```.*?^```[^\n]*', lambda m: '\n' * m[0].count('\n'), source)
    prose = re.sub(r'`[^`]*`', '', prose)
    for match in re.finditer(r'\]\((<?[^\s)]+>?)\)', prose):
        target = match.group(1).strip('<>')
        parsed = urlsplit(target)
        if parsed.scheme or parsed.netloc or not parsed.path:
            continue
        destination = path.parent / unquote(parsed.path)
        if not destination.exists():
            failures.append(f'{name}: missing {target}')
if failures:
    raise SystemExit('\n'.join(failures))
print(f'Local Markdown links checked in {count} documents.')
