#!/usr/bin/env python3
"""Fetch the DF19 held-out fixtures (fixtures.tsv) with DF17's acquisition rules.

usage: fetch.py OUTPUT [--reverse]

Rows reuse DF17's pinned wire and object digests; rows whose object digest
is '-' are recorded (printed) on acquisition and must match a second
acquisition made with --reverse into another directory.
"""
import argparse, csv, importlib.util, subprocess
from pathlib import Path

here = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('df17fetch', here.parent / 'DF17' / 'fetch.py')
df17 = importlib.util.module_from_spec(spec)
spec.loader.exec_module(df17)


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('output', type=Path)
    ap.add_argument('--reverse', action='store_true')
    a = ap.parse_args()
    rows = list(csv.DictReader(open(here / 'fixtures.tsv'), delimiter='\t'))
    if a.reverse:
        rows.reverse()
    a.output.mkdir(parents=True, exist_ok=True)
    for row in rows:
        target = a.output / row['object']
        wire = a.output / ('wire-' + row['object'])
        subprocess.run(['curl', '-fsSL', '--retry', '3', '--max-time', '300', row['url'], '-o', wire], check=True)
        if row['wire_sha256'] != '-' and df17.sha(wire) != row['wire_sha256']:
            raise SystemExit(f'{wire.name}: wire digest mismatch')
        df17.obtain(row, wire, target, a.output)
        got = (target.stat().st_size, df17.sha(target))
        if row['object_sha256'] != '-' and got != (int(row['object_bytes']), row['object_sha256']):
            raise SystemExit(f"{target.name}: expected {row['object_bytes']} {row['object_sha256']}, got {got}")
        wire.unlink()
        print(row['object'], got[0], got[1], sep='\t', flush=True)


if __name__ == '__main__':
    main()
