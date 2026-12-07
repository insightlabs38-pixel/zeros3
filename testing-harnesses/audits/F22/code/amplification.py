#!/usr/bin/env python3
"""Build AMPLIFICATION.tsv from iobench receipts (per phase, with counter provenance).

usage: amplification.py OUT.tsv RECEIPTS.jsonl...
Ratios are to logical bytes acknowledged (PUT) or returned (GET). Sources:
proc = /proc/<engine pid>/io and rusage (rchar/wchar count page-cache traffic;
read_bytes/write_bytes count block I/O the process caused, write_bytes counts
dirtied pages); blk = /proc/diskstats for vda (guest block layer, includes ext4
journal writes, not the medium); alloc = st_blocks*512 over the store.
"""
import json, sys

out, srcs = sys.argv[1], sys.argv[2:]
hdr = ['source', 'label', 'phase', 'ops', 'logical_B', 'logical_per_op', 'rchar_x', 'wchar_x', 'proc_read_x', 'proc_write_x',
       'blk_write_x', 'blk_write_per_op_B', 'blk_writes_per_op', 'flushes_per_op', 'alloc_growth_x', 'counters']
rows = []
for src in srcs:
    for line in open(src):
        r = json.loads(line)
        ph = r['phases']
        for j, p in enumerate(ph):
            if p['phase'] in ('drain-syncfs', 'stop', 'final'):
                continue
            ops, logical = p.get('ops', 0), p.get('logical_bytes', 0)
            if r.get('scenario') == 'exec':
                ops, logical = 1, 0
            if not ops:
                continue
            pr, d = p['proc'], p['disk']
            drain = ph[j + 1]['disk']['SectorsW'] * 512 if j + 1 < len(ph) and ph[j + 1]['phase'] == 'drain-syncfs' else 0
            blk = d['SectorsW'] * 512 + drain
            x = lambda v: round(v / logical, 3) if logical else ''
            alloc = p.get('alloc') or {}
            growth = (alloc.get('alloc_total', 0) - p.get('alloc_pre', 0)) if alloc else None
            rows.append([src.split('/raw/')[-1], r['label'], p['phase'], ops, logical, round(logical / ops) if ops else 0,
                         x(pr['RChar']), x(pr['WChar']), x(pr['ReadBytes']), x(pr['WriteBytes']), x(blk), round(blk / ops),
                         round(d['Writes'] / ops, 2), round(d['Flushes'] / ops, 3),
                         x(growth) if growth is not None else '', 'proc+blk(+drain)' + ('+alloc' if alloc else '')])
with open(out, 'w') as f:
    f.write('\t'.join(hdr) + '\n')
    for row in rows:
        f.write('\t'.join(str(v) for v in row) + '\n')
print(len(rows), 'rows')
