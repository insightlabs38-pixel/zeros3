#!/usr/bin/env python3
"""Fetch the DF23 codec corpus and check every wire and object SHA-256.

Six categories (source, binary, database, logjson, model, entropy), each split
into dev (development), val (validation) and confirm (untouched until the
final confirmation). --record fills missing hashes in corpus.tsv on first
acquisition only; afterwards every fetch must reproduce the recorded bytes.
"""
import argparse
import csv
import gzip
import hashlib
import shutil
import subprocess
import zipfile
from pathlib import Path

HERE = Path(__file__).resolve().parent


def digest(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def extract(how, wire, target):
    with target.open("wb") as out:
        if how.startswith("tgz:"):
            subprocess.run(["tar", "-xzOf", wire, how[4:]], stdout=out, check=True)
        elif how.startswith("zip:"):
            with zipfile.ZipFile(wire) as z, z.open(how[4:]) as src:
                shutil.copyfileobj(src, out)
        elif how.startswith("gzhead:"):
            # the first N decompressed bytes, cut back to a whole line (streamed)
            n = int(how[7:])
            with gzip.open(wire, "rb") as src:
                data = src.read(n)
            out.write(data[: data.rfind(b"\n") + 1])
        elif how == "xz":
            subprocess.run(["xz", "-dc", wire], stdout=out, check=True)
        elif how == "gz":
            subprocess.run(["gzip", "-dc", wire], stdout=out, check=True)
        elif how == "raw":
            with wire.open("rb") as src:
                shutil.copyfileobj(src, out)
        else:
            raise ValueError(how)


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("output", type=Path)
    ap.add_argument("--set", default="", help="dev, val or confirm (default: all)")
    ap.add_argument("--record", action="store_true")
    a = ap.parse_args()
    table = HERE / "corpus.tsv"
    with table.open() as f:
        rows = list(csv.DictReader(f, delimiter="\t"))
    a.output.mkdir(parents=True, exist_ok=True)
    for row in rows:
        if a.set and row["set"] != a.set:
            continue
        wire = a.output / ("wire-" + row["object"])
        target = a.output / row["object"]
        if not wire.exists():
            part = wire.with_suffix(".part")
            for attempt in range(4):
                if subprocess.run(["curl", "-fsSL", "--retry", "3", "--max-time", "600", row["url"], "-o", part]).returncode == 0:
                    break
            else:
                raise SystemExit(f"{row['url']}: download failed")
            part.rename(wire)
        extract(row["how"], wire, target)
        got = {"wire_sha256": digest(wire), "object_bytes": str(target.stat().st_size), "object_sha256": digest(target)}
        for k, v in got.items():
            if row[k] == "-" and a.record:
                row[k] = v
            elif row[k] != v:
                raise SystemExit(f"{row['object']}: {k} expected {row[k]}, got {v}")
        print(row["object"], row["set"], got["object_bytes"], got["object_sha256"][:16], sep="\t", flush=True)
    if a.record:
        with table.open("w", newline="") as f:
            w = csv.DictWriter(f, fieldnames=list(rows[0]), delimiter="\t", lineterminator="\n")
            w.writeheader()
            w.writerows(rows)


if __name__ == "__main__":
    main()
