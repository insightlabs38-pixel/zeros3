#!/usr/bin/env python3
"""Acquire only the registered gzip wire and independent plaintext hashes."""
import argparse
import gzip
import hashlib
import pathlib
import subprocess
import tempfile


def digest(path, opener):
    with opener(path, "rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("split", choices=("development", "confirmation"))
    parser.add_argument("destination", type=pathlib.Path)
    parser.add_argument("--reverse", action="store_true")
    options = parser.parse_args()
    options.destination.mkdir(parents=True, exist_ok=True)
    manifest = pathlib.Path(__file__).with_name("fixtures.tsv")
    lines = [line.split("\t") for line in manifest.read_text().splitlines()]
    rows = [row for row in lines if row[0] == options.split]
    if options.reverse:
        rows.reverse()
    for _, family, name, size, wire, plain, url in rows:
        with tempfile.TemporaryDirectory(dir=options.destination) as staging:
            path = pathlib.Path(staging) / name
            subprocess.run(["curl", "--fail", "--silent", "--show-error", "--location",
                            "--retry", "2", "--max-time", "55", "-o", str(path), url], check=True)
            if path.stat().st_size != int(size) or digest(path, open) != wire:
                raise SystemExit(f"compressed fixture mismatch for {name}")
            if digest(path, gzip.open) != plain:
                raise SystemExit(f"inflated fixture mismatch for {name}")
            path.replace(options.destination / name)
            print(f"{family}\t{name}\t{size}\t{wire}\t{plain}\t{url}", flush=True)


if __name__ == "__main__":
    main()
