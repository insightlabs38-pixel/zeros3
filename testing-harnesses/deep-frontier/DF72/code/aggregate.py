#!/usr/bin/env python3
"""Medians per (store, bin, arm, phase) of raw/pass.jsonl; phase 0 = passes until quiet, 1 = after reopen."""
import json, collections, statistics as st, sys
rows = [json.loads(l) for l in open(sys.argv[1] if len(sys.argv) > 1 else 'raw/pass.jsonl')]
d = collections.defaultdict(list)
for j in rows:
    d[(j['store'], j['bin'], j['arm'], j['round'], j['phase'])].append(j)
agg = collections.defaultdict(list)
for k, v in d.items():
    agg[k[:3] + (k[4],)].append(dict(
        passes=sum(1 for j in v if j['written'] or j['retired']), phys0=v[0]['phys_before'], phys=v[-1]['phys'],
        cpu=sum(j['cpu_ms'] for j in v), wall=sum(j['wall_ms'] for j in v), bw=sum(j['bytes_written'] for j in v),
        probe=sum(j['probe'] for j in v), rd=v[-1]['dev_read'], heap=max(j['heap_peak'] for j in v)))
print('store bin arm phase | passes MB_before MB_after cpu_s wall_s wrote_MB probe_MB last_dev_read_MB heap_MiB')
for k in sorted(agg):
    v = agg[k]; m = lambda x: st.median(a[x] for a in v)
    print(*k, '| %d %.2f %.2f %.2f %.2f %.1f %.2f %.1f %.0f' % (m('passes'), m('phys0')/1e6, m('phys')/1e6, m('cpu')/1e3,
          m('wall')/1e3, m('bw')/1e6, m('probe')/1e6, m('rd')/1e6, m('heap')/2**20))
