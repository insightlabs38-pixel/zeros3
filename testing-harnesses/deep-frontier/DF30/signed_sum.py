#!/usr/bin/env python3
"""signed_sum.py SIGNED.jsonl: per pair, the stores (form, allocation, optimize time) and the cold signed GET
latency of each lane and read size (median, p90, max, samples)."""
import json, sys
from collections import defaultdict

stores, reads = [], defaultdict(list)
for line in open(sys.argv[1]):
    r = json.loads(line)
    if r.get('kind') == 'store':
        stores.append(r)
    elif r.get('kind') == 'signed':
        reads[(r['pair'], r['mode'], r['lane'])].append(r['us'] / 1000)
for s in stores:
    print(f"{s['pair']:18} {s['lane']:5} forms {s['by_form']} allocated {s['allocated']/1e6:.3f} MB, optimize {s['optimize_s']:.1f} s")
q = lambda v, p: sorted(v)[min(len(v) - 1, int(p * len(v)))]
for (pair, mode, lane), v in sorted(reads.items()):
    print(f"{pair:18} {mode:8} {lane:5} n={len(v):3} p50 {q(v, .5):9.1f} ms  p90 {q(v, .9):9.1f} ms  max {max(v):9.1f} ms")
