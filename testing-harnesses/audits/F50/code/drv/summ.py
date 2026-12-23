"""Summarize sweep rows: medians over rounds per (workload, arm). usage: summ.py SWEEP.jsonl"""
import json, sys, statistics as st
from collections import defaultdict

rows = [json.loads(l) for l in open(sys.argv[1])]
g = defaultdict(list)
for r in rows:
    g[(r['spec'], r['arm'])].append(r)
def med(xs):
    return st.median(xs) if xs else 0
print('| workload | arm | n | ops/s | MB/s | p50 ms | p99 ms | srv CPU ms/op | dev writes B/op | settled MB | log B/op |')
print('|---|---|---|---|---|---|---|---|---|---|---|')
for (spec, arm), rs in sorted(g.items()):
    ops = med([r['load_ops'] for r in rs])
    print('| %s | %s | %d | %.0f | %.1f | %.2f | %.2f | %.3f | %.0f | %s | %s |' % (
        spec.replace('.json', ''), arm, len(rs),
        med([r['load_ops_per_s'] for r in rs]), med([r['load_mb_per_s'] for r in rs]),
        med([r['load_lat_ms']['p50'] for r in rs]), med([r['load_lat_ms']['p99'] for r in rs]),
        med([sum(r['srv_cpu_ms']) / r['load_ops'] for r in rs]),
        med([sum(r['srv_write_bytes']) / r['load_ops'] for r in rs]),
        ('%.2f' % (med([sum(r['alloc_settled']) for r in rs]) / 1e6)) if 'alloc_settled' in rs[0] else '',
        ('%.0f' % med([r.get('load_replog_bytes', 0) / r['load_ops'] for r in rs])) if rs[0].get('replog') else ''))
# A/A spread
print()
for spec in sorted({r['spec'] for r in rows}):
    a = [r for r in rows if r['spec'] == spec and r['arm'] == 'p1']
    b = [r for r in rows if r['spec'] == spec and r['arm'] == 'p1aa']
    if a and b:
        x, y = med([r['load_ops_per_s'] for r in a]), med([r['load_ops_per_s'] for r in b])
        rng = [r['load_ops_per_s'] for r in a + b]
        print('A/A %s: p1 %.0f, p1aa %.0f ops/s (diff %.1f%%; range %.0f-%.0f)' % (spec, x, y, 100 * abs(x - y) / x, min(rng), max(rng)))
bad = [r['label'] for r in rows if r['verify'].get('mismatches', 1) != 0]
print('runs %d, verify failures %d %s' % (len(rows), len(bad), bad[:5]))
