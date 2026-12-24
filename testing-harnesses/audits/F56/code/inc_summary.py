#!/usr/bin/env python3
"""inc_summary.py FILE...: the incremental pull lane summed over the layers of the pulled image, per store, method, rep."""
import json, sys, collections
agg = collections.defaultdict(lambda: collections.defaultdict(float))
for f in sys.argv[1:]:
    for l in open(f):
        r = json.loads(l)
        k = (r['arm'], r['how'], r['rep'])
        for x in ('gz', 'wire', 'reqs', 'fetched', 'wire_gz1_model', 'chunked_model', 'wall_ms', 'server_cpu', 'client_cpu'):
            agg[k][x] += r[x]
        agg[k]['skipped'] += r['skipped']
for k, v in sorted(agg.items()):
    print("%-14s %-3s rep%d wire=%6.1fMB reqs=%4d skipped=%d fetched=%6.1fMB model(gz1)=%6.1fMB model(per-file gz6)=%6.1fMB wall=%5.2fs srv=%5.2fs cli=%5.2fs" % (
        k[0], k[1], k[2], v['wire'] / 1e6, v['reqs'], v['skipped'], v['fetched'] / 1e6, v['wire_gz1_model'] / 1e6, v['chunked_model'] / 1e6, v['wall_ms'] / 1e3, v['server_cpu'], v['client_cpu']))
