#!/usr/bin/env python3
# groupsum.py FILE: medians of group.sh output per (flush, rate).
import json, sys, collections, statistics as st
d = collections.defaultdict(list)
for l in open(sys.argv[1]):
    r = json.loads(l)['r']; d[(r['flush_us'], r['rate'])].append(r)
print('flush_us rate | puts mean_group syncs/put p50 p95 p99 leader_p50 leader_p99 cpu_ms/s (ms, medians of reps)')
for k in sorted(d):
    v = d[k]; m = lambda f: round(st.median(y[f] for y in v), 3)
    print(k, '|', m('puts'), m('mean_group'), m('syncs_per_put'), m('p50'), m('p95'), m('p99'), m('leader_p50'), m('leader_p99'), round(st.median(y['cpu_ms'] * 1000 / y['wall_ms'] for y in v)))
