#!/usr/bin/env python3
"""Fetch and independently validate pinned DF8 release bytes."""

import argparse
import csv
import gzip
import hashlib
import io
from pathlib import Path
import urllib.request


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("split", choices=("development", "confirmation", "reserve"))
    p.add_argument("directory", type=Path)
    args = p.parse_args()
    args.directory.mkdir(parents=True, exist_ok=True)
    manifest = Path(__file__).with_name("fixtures.tsv")
    with manifest.open() as pins:
        for row in csv.DictReader(pins, delimiter="\t"):
            if row["split"] != args.split:
                continue
            size = int(row["wire_bytes"])
            with urllib.request.urlopen(row["url"], timeout=30) as response:
                data = response.read(size + 1)
            if len(data) != size or hashlib.sha256(data).hexdigest() != row["wire_sha256"]:
                raise ValueError(f"unexpected release bytes for {row['name']}")
            with gzip.GzipFile(fileobj=io.BytesIO(data)) as stream:
                plain = stream.read((160 << 20) + 1)
            if len(plain) > 160 << 20 or hashlib.sha256(plain).hexdigest() != row["plain_sha256"]:
                raise ValueError(f"unexpected inflated bytes for {row['name']}")
            (args.directory / row["name"]).write_bytes(data)
            print(row["name"], row["wire_sha256"], flush=True)


if __name__ == "__main__":
    main()
