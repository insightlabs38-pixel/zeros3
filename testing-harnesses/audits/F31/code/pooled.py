#!/usr/bin/env python3
"""Secondary (not a decision metric): read latency pooled over all seeds of a cell, from runs/*/req.csv.gz.
Prints per cell the pooled read p50/p99/p999, the per-seed p99 range, and the pooled ratio to INC."""
import json, sys, gzip, csv, os, collections
F = '/home/user/f31'
R = [json.loads(l) for l in open(sys.argv[1] if len(sys.argv) > 1 else F + '/stage/raw/results.jsonl')]
mix = sys.argv[2] if len(sys.argv) > 2 else 'W'
def q(v, p): v = sorted(v); return v[min(len(v) - 1, int(p * len(v)))]
C = collections.defaultdict(list)
for r in R:
    if r.get('mix', 'W') != mix or r['run'].startswith('SC_'): continue
    C[(r['bg'], r['reg'], r['arm'] + ('_aa' if r['run'].endswith('_aa') else ''))].append(r)
P = {}
for k, rs in sorted(C.items()):
    lat = []
    for r in rs:
        p = os.path.join(F, 'runs', r['run'], 'req.csv.gz')
        if not os.path.exists(p): continue
        for x in csv.DictReader(gzip.open(p, 'rt')):
            if x['cls'] in ('get_range', 'get_small', 'head', 'list') and x['drop'] != 'true' and x['err'] != 'true':
                lat.append(float(x['end_ms']) - float(x['intend_ms']))
    if lat:
        P[k] = dict(n_runs=len(rs), n=len(lat), p50=round(q(lat, .5), 1), p99=round(q(lat, .99), 1), p999=round(q(lat, .999), 1),
                    seed_p99=[r['read']['p99'] for r in rs])
for k, m in P.items():
    b = P.get((k[0], k[1], 'INC'))
    if b and k[2] != 'INC': m['r_p99_pooled'] = round(m['p99'] / b['p99'], 2)
    print(json.dumps({'bg': k[0], 'reg': k[1], 'arm': k[2], **m}))
