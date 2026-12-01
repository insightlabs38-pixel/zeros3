#!/usr/bin/env python3
"""Acquire registered DF14 source wires and extract exact tar bytes."""
import argparse
import csv
import gzip
import hashlib
from pathlib import Path
import shutil
import subprocess


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("output", type=Path)
    p.add_argument("--reverse", action="store_true")
    p.add_argument("--reuse", action="store_true")
    args = p.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    with Path(__file__).with_name("fixtures.tsv").open() as source:
        rows = list(csv.DictReader(source, delimiter="\t"))
    for row in (reversed(rows) if args.reverse else rows):
        wire = args.output / row["name"]
        tar = wire.with_suffix("")
        if not args.reuse:
            subprocess.run(["curl", "-fsSL", "--retry", "2", "--max-time", "45", row["url"], "-o", wire], check=True)
        sha = digest(wire)
        if sha != row["sha256"]:
            raise ValueError(f"{wire.name}: hash {sha} differs from the registered pin")
        with gzip.open(wire, "rb") as source, tar.open("wb") as out:
            shutil.copyfileobj(source, out)
        print(wire.name, wire.stat().st_size, sha, tar.name, tar.stat().st_size, digest(tar), sep="\t", flush=True)


if __name__ == "__main__":
    main()
