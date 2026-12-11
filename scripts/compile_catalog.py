"""Compile a GNU PO catalog next to its source, or verify the checked-in MO."""
import argparse
import os
from pathlib import Path
import subprocess
import tempfile


def compile_catalog(source, check=False):
    if source.suffix != ".po":
        raise ValueError("expected a .po catalog")
    target = source.with_suffix(".mo")
    compiled = subprocess.run(
        ["msgfmt", "--check", "--no-hash", "--endianness=little", "-o", "-", str(source)],
        check=True, stdout=subprocess.PIPE,
    ).stdout
    if target.is_file() and target.read_bytes() == compiled:
        return
    if check:
        raise ValueError(f"regenerate {target} from {source}")
    # Complete validation and write in the destination directory before replacing
    # the last good catalog. Readers can continue using their existing bytes.
    with tempfile.NamedTemporaryFile(dir=target.parent, delete=False) as out:
        tmp = Path(out.name)
        try:
            out.write(compiled)
            out.close()
            tmp.chmod(0o644)
            os.replace(tmp, target)
        finally:
            tmp.unlink(missing_ok=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    parser.add_argument("source", type=Path)
    args = parser.parse_args()
    try:
        compile_catalog(args.source, args.check)
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        parser.exit(1, f"{exc}\n")
