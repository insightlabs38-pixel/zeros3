#!/usr/bin/env python3
"""Reacquire the registered DF13 wire fixtures and verify their exact bytes."""
import argparse
import csv
import gzip
import hashlib
from pathlib import Path
import shutil
import subprocess
import tarfile


def verify(path, expected):
    with path.open("rb") as stream:
        actual = hashlib.file_digest(stream, "sha256").hexdigest()
    if actual != expected:
        raise ValueError(f"{path.name}: expected {expected}, received {actual}")
    print(path.name, path.stat().st_size, actual, sep="\t", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--reverse", action="store_true")
    parser.add_argument("--reuse", action="store_true")
    parser.add_argument("--cohort", action="store_true")
    args = parser.parse_args()
    args.directory.mkdir(parents=True, exist_ok=True)
    with Path(__file__).with_name("cohort.tsv" if args.cohort else "fixtures.tsv").open() as source:
        rows = list(csv.DictReader(source, delimiter="\t"))
    for row in (reversed(rows) if args.reverse else rows):
        path = args.directory / row["name"]
        if not args.reuse:
            subprocess.run(["curl", "-fsSL", "--retry", "2", "--max-time", "45", row["url"], "-o", path], check=True)
        verify(path, row["sha256"])
        if path.suffix == ".gz":
            with gzip.open(path) as source, path.with_suffix("").open("wb") as out:
                shutil.copyfileobj(source, out)
        elif path.suffix == ".deb":
            with subprocess.Popen(["dpkg-deb", "--fsys-tarfile", path], stdout=subprocess.PIPE) as dpkg:
                with tarfile.open(fileobj=dpkg.stdout, mode="r|*") as archive, path.with_suffix(".elf").open("wb") as out:
                    for ent in archive:
                        if ent.name == "./usr/bin/nasm":
                            with archive.extractfile(ent) as source:
                                shutil.copyfileobj(source, out)
                if dpkg.wait():
                    raise RuntimeError(f"dpkg-deb failed for {path.name}")
    if not args.cohort:
        for line in Path(__file__).with_name("extracted.sha256").read_text().splitlines():
            sha, name = line.split(None, 1)
            verify(args.directory / name, sha)


if __name__ == "__main__":
    main()
