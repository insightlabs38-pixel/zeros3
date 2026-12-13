#!/usr/bin/env python3
"""Summarize one runmulti.sh directory: per-store summaries (anal.py) and a combined view.
Combined CPU, goroutines, threads and fds are sums; RSS and live heap are the sum of per-store maxima
(an upper bound, since peaks need not coincide). Read percentiles come from all stores' requests merged."""
import json, sys, os, csv, glob
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from anal import summarize, q
d = sys.argv[1]; n = len(glob.glob(os.path.join(d, 'srv*.jsonl')))
per = []; rd = []; al = []; drops = errs = ok = 0; okb = 0
for i in range(1, n + 1):
    s = os.path.join(d, 's%d' % i); os.makedirs(s, exist_ok=True)
    for a, b in (('srv.jsonl', 'srv%d.jsonl'), ('srv.log', 'srv%d.log'), ('req.csv', 'req%d.csv'), ('load.json', 'load%d.json')):
        t = os.path.join(s, a)
        if not os.path.exists(t): os.symlink(os.path.join('..', b % i), t)
    per.append(summarize(s))
    for r in csv.DictReader(open(os.path.join(d, 'req%d.csv' % i))):
        if r['drop'] == 'true': drops += 1; continue
        if r['err'] == 'true': errs += 1; continue
        l = float(r['end_ms']) - float(r['intend_ms']); al.append(l); ok += 1; okb += int(r['bytes'])
        if r['cls'] in ('get_range', 'get_small', 'head', 'list'): rd.append(l)
cpu = sum(p['cpu_s'] for p in per)
out = {'run': os.path.basename(d.rstrip('/')), 'stores': n, 'cpu_s': round(cpu, 1),
       'read': {'p50': round(q(rd, .5), 1), 'p99': round(q(rd, .99), 1), 'p999': round(q(rd, .999), 1)},
       'all': {'p50': round(q(al, .5), 1), 'p99': round(q(al, .99), 1)}, 'drops': drops, 'errs': errs, 'ok': ok,
       'useful_mb_per_cpu_s': round((okb / 2**20) / max(cpu, 1e-9), 1),
       'rss_sum_of_max_mb': sum(p['rss_max_mb'] for p in per), 'live_sum_of_max_mb': sum(p['live_max_mb'] for p in per),
       'gomem_sum_of_max_mb': sum(p['gomem_max_mb'] for p in per),
       'goroutines_sum': sum(p['goroutines_max'] for p in per), 'threads_sum': sum(p['threads_max'] for p in per),
       'fds_sum': sum(p['fds_max'] for p in per), 'gc_cpu_s': round(sum(p['gc_cpu_s'] for p in per), 2),
       'maint_reclaim_mb_s': round(sum(p['maint_reclaim_mb_s'] for p in per), 1),
       'sched_p99_ms_med_max': max(p['sched_p99_ms_med'] for p in per), 'per_store_read_p99': [p['read']['p99'] for p in per]}
print(json.dumps(out))
