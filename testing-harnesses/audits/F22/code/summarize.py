#!/usr/bin/env python3
"""Per-phase summary of iobench receipts: per-op and per-logical-byte I/O.

usage: summarize.py RECEIPTS.jsonl [--tsv OUT] [--labels a,b]
Columns: label, phase, ops, logical, wall, lat p50/p99, CPU, and per op:
process wchar/write_bytes/syscw, block-layer sectors written (bytes), block
writes, flushes; plus the following drain phase's block bytes, and alloc delta.
"""
import json, sys

rows = []
args = sys.argv[1:]
tsv = None
labels = None
src = args[0]
i = 1
while i < len(args):
    if args[i] == '--tsv':
        tsv = args[i + 1]; i += 2
    elif args[i] == '--labels':
        labels = set(args[i + 1].split(',')); i += 2
    else:
        sys.exit('bad arg')
hdr = ['label', 'phase', 'ops', 'logical_B', 'wall_s', 'p50_ms', 'p99_ms', 'cpu_s', 'ops_per_s',
       'wchar_per_op', 'proc_write_bytes_per_op', 'syscw_per_op', 'rchar_per_op', 'proc_read_bytes_per_op',
       'blk_write_B_per_op', 'blk_writes_per_op', 'flushes_per_op', 'drain_blk_B_per_op',
       'blk_write_amp', 'alloc_delta_per_op', 'alloc_total']
for line in open(src):
    r = json.loads(line)
    if labels and r['label'] not in labels:
        continue
    ph = r['phases']
    for j, p in enumerate(ph):
        if p['phase'] in ('drain-syncfs', 'stop', 'final') or not p.get('ops'):
            continue
        ops = p['ops']
        d = p['disk']
        pr = p['proc']
        drain = ph[j + 1]['disk']['SectorsW'] * 512 if j + 1 < len(ph) and ph[j + 1]['phase'] == 'drain-syncfs' else 0
        alloc = p.get('alloc') or {}
        lat = p.get('lat_ms') or {}
        logical = p.get('logical_bytes', 0)
        blk = d['SectorsW'] * 512
        row = [r['label'], p['phase'], ops, logical, round(p['wall_s'], 3), round(lat.get('p50', 0), 3), round(lat.get('p99', 0), 3),
               round(pr['UserS'] + pr['SysS'], 2), round(ops / p['wall_s'], 1) if p['wall_s'] else 0,
               round(pr['WChar'] / ops), round(pr['WriteBytes'] / ops), round(pr['SysCW'] / ops, 2),
               round(pr['RChar'] / ops), round(pr['ReadBytes'] / ops),
               round(blk / ops), round(d['Writes'] / ops, 2), round(d['Flushes'] / ops, 3), round(drain / ops),
               round((blk + drain) / logical, 3) if logical else '',
               round((alloc.get('alloc_total', 0) - p.get('alloc_pre', 0)) / ops) if alloc else '',
               alloc.get('alloc_total', '')]
        rows.append(row)
w = [max(len(str(x)) for x in col) for col in zip(hdr, *rows)] if rows else []
print('  '.join(h.rjust(n) for h, n in zip(hdr, w)))
for row in rows:
    print('  '.join(str(x).rjust(n) for x, n in zip(row, w)))
if tsv:
    with open(tsv, 'w') as f:
        f.write('\t'.join(hdr) + '\n')
        for row in rows:
            f.write('\t'.join(str(x) for x in row) + '\n')
