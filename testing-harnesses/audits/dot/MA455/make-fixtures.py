#!/usr/bin/env python3
"""Build bounded Zstandard fixtures from SHA-pinned release archives."""
import gzip
import hashlib
from pathlib import Path
import subprocess
import sys

source, output = map(Path, sys.argv[1:])
output.mkdir(parents=True, exist_ok=True)
for line in (Path(__file__).parent / "raw/originals.sha256").read_text().splitlines():
    sha, name = line.split()
    p = source / name
    assert hashlib.sha256(p.read_bytes()).hexdigest() == sha, name
    fam = name.split("-")[0]
    tar = output / (fam + ".tar")
    with gzip.open(p, "rb") as g:
        tar.write_bytes(g.read(3 << 20))
    for level in [3, 9]:
        subprocess.run(["zstd", "-q", "-T1", "-f", "-" + str(level), "-o",
                        str(output / f"{fam}-{level}.zst"), str(tar)], check=True)
