"""Verify an installed TypeScript SDK against its live schema, source, bundle and tarball."""
import hashlib
import tarfile


def verify_package(package, example, assets, schema):
    artifacts = {
        'operations_sha256': example / 'browser-client/operations.json',
        'schema_sha256': schema, 'package_sha256': assets / 'client.tgz',
        'bundle_sha256': assets / 'consumer.js', 'source_sha256': example / 'browser-client/src/client.ts',
        'consumer_sha256': example / 'testdata/browser' / 'typescript_consumer.ts', 'types_sha256': example / 'testdata/browser' / 'typescript_types.ts',
        'wire_sha256': example / 'testdata/browser' / 'typescript_wire.mjs',
    }
    compiled = [('dist/client.js', 'module_sha256'), ('dist/client.d.ts', 'declarations_sha256')]
    if example.name == 'article':
        compiled.extend([('dist/identity.js', 'identity_module_sha256'),
                         ('dist/identity.d.ts', 'identity_declarations_sha256')])
    files = sorted(['README.md', 'package.json', *(name for name, _ in compiled)])
    if (package.get('name') != '@godj-example/' + example.name + '-client' or package.get('version') != '0.0.0'
            or package.get('files') != files
            or any(package.get(key) != hashlib.sha256(path.read_bytes()).hexdigest() for key, path in artifacts.items())):
        raise ValueError('TypeScript SDK package or browser bundle differs from the verified input')
    with tarfile.open(assets / 'client.tgz', 'r:gz') as archive:
        if (sorted(archive.getnames()) != ['package/' + name for name in files]
                or any(not member.isfile() or member.size > (1 << 20) for member in archive.getmembers())):
            raise ValueError('unexpected file in the browser SDK')
        for name in ('README.md', 'package.json'):
            with archive.extractfile('package/' + name) as stream:
                if stream.read() != (example / 'browser-client' / name).read_bytes():
                    raise ValueError('browser SDK package metadata differs from its source')
        for name, key in compiled:
            with archive.extractfile('package/' + name) as stream:
                if hashlib.sha256(stream.read()).hexdigest() != package.get(key):
                    raise ValueError('installed SDK differs from the module in the tarball')
