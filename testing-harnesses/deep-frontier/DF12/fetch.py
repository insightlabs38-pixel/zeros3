#!/usr/bin/env python3
"""Fetch registered DF12 wire inputs and check the exact extracted objects."""
import argparse
import csv
import hashlib
from pathlib import Path
import subprocess


def check(path, size, sha):
    with path.open("rb") as source:
        actual = hashlib.file_digest(source, "sha256").hexdigest()
    if path.stat().st_size != int(size) or actual != sha:
        raise ValueError(f"{path.name}: expected {size} B at {sha}, got {path.stat().st_size} B at {actual}")


def extract(row, wire, target):
    with target.open("wb") as out:
        if row["codec"] == "gzip":
            subprocess.run(["gzip", "-cd", wire], stdout=out, check=True)
        elif row["codec"] == "tar":
            subprocess.run(["tar", "-xzOf", wire, row["member"]], stdout=out, check=True)
        else:
            with subprocess.Popen(["dpkg-deb", "--fsys-tarfile", wire], stdout=subprocess.PIPE) as dpkg:
                subprocess.run(["tar", "-xOf", "-", row["member"]], stdin=dpkg.stdout, stdout=out, check=True)
                if dpkg.wait():
                    raise RuntimeError(f"dpkg-deb failed for {wire.name}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("--reverse", action="store_true")
    args = parser.parse_args()
    with Path(__file__).with_name("fixtures.tsv").open() as source:
        rows = list(csv.DictReader(source, delimiter="\t"))
    args.output.mkdir(parents=True, exist_ok=True)
    for row in (reversed(rows) if args.reverse else rows):
        wire = args.output / row["wire"]
        target = args.output / row["object"]
        subprocess.run(["curl", "-fsSL", "--retry", "2", "--max-time", "45", row["url"], "-o", wire], check=True)
        check(wire, row["wire_bytes"], row["wire_sha256"])
        extract(row, wire, target)
        check(target, row["object_bytes"], row["object_sha256"])
        print(target.name, row["object_bytes"], row["object_sha256"], sep="\t", flush=True)


if __name__ == "__main__":
    main()
