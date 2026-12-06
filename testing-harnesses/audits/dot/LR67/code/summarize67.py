"""Summarize complete native LR67 archive price rows (Go escaped tabs allowed)."""
import argparse
import csv
import sys

FIELDS = ('family mode cap versions records pack_B catalog_B all_B last_increment_B '
          'survivor_B full_reads full_fetched_B full_inflated_B cold_p95_fetched_B '
          'cold_p95_inflated_B cold_p95_ns write_ns full_decode_ns worst_decode_ns').split()

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('receipts', nargs='+')
p.add_argument('--raw', action='store_true')
a = p.parse_args()
rows = []
for receipt in a.receipts:
    with open(receipt, encoding='utf-8') as handle:
        for line in handle:
            if ': price67' not in line:
                continue
            raw = line.split(': price67', 1)[1].replace('\\t', '\t').strip().split('\t')
            if len(raw) != len(FIELDS):
                raise ValueError((receipt, raw))
            rows.append(dict(zip(FIELDS, [*raw[:2], *map(int, raw[2:])])))
w = csv.writer(sys.stdout, delimiter='\t', lineterminator='\n')
if a.raw:
    w.writerow(FIELDS)
    for r in rows:
        w.writerow([r[k] for k in FIELDS])
else:
    axes = FIELDS[7:15]
    solo = {(r['family'], r['cap']): r for r in rows if r['mode'] == 'solo'}
    w.writerow([*FIELDS[:3], *[k + '_vs_solo' for k in axes]])
    for r in rows:
        b = solo.get((r['family'], r['cap']))
        if b is None:
            continue
        w.writerow([*[r[k] for k in FIELDS[:3]], *[f"{r[k]/b[k]:.4f}" for k in axes]])
