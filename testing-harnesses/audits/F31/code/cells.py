#!/usr/bin/env python3
"""Medians per (bg, reg, arm) over seeds and ratios to INC, from raw/results.jsonl."""
import json, sys, statistics as st, collections
R = [json.loads(l) for l in open(sys.argv[1] if len(sys.argv) > 1 else '/home/user/f31/stage/raw/results.jsonl')]
mix = sys.argv[2] if len(sys.argv) > 2 else 'W'
R = [r for r in R if r.get('mix', 'W') == mix and not r['run'].startswith('SC_')]  # scale-curve runs are summarized separately
def prog(r):
    if r['bg'] == 'maint': return r.get('maint_reclaim_mb_s')
    if r['bg'] == 'opt': return r.get('opt_slice_s')
    if r['bg'] == 'verifydeep': return r.get('verify_s') or 40.0
    return None
C = collections.defaultdict(list)
for r in R:
    arm = r['arm'] + ('_aa' if r['run'].endswith('_aa') else '')
    C[(r['bg'], r['reg'], arm)].append(r)
def med(v):
    v = [x for x in v if x is not None]
    return round(st.median(v), 2) if v else None
rows = []
for (bg, reg, arm), rs in sorted(C.items()):
    m = dict(n=len(rs), rp99=med([r['read']['p99'] for r in rs]), rp50=med([r['read']['p50'] for r in rs]),
             ap99=med([r['all']['p99'] for r in rs]), prog=med([prog(r) for r in rs]), cpu=med([r['cpu_s'] for r in rs]),
             live=med([r['live_max_mb'] for r in rs]), gomem=med([r['gomem_max_mb'] for r in rs]), rss=med([r['rss_max_mb'] for r in rs]),
             drops=sum(r['drops'] for r in rs), errs=sum(r['errs'] for r in rs), gc=med([r['gc_cpu_s'] for r in rs]),
             thr=med([r['throttled_s'] for r in rs]), sched=med([r['sched_p99_ms_med'] for r in rs]),
             vbg=med([(r.get('read_during_bg') or {}).get('p99') for r in rs]), ccHit=med([r['cc_hit'] for r in rs]),
             bt=med([r['byte_time_gbs'] for r in rs]), sfin=med([r.get('store_gb_final') for r in rs]), eff=med([r['useful_mb_per_cpu_s'] for r in rs]))
    rows.append(((bg, reg, arm), m))
base = {k[:2]: m for k, m in rows if k[2] == 'INC'}
out = []
for (bg, reg, arm), m in rows:
    b = base.get((bg, reg))
    if b and arm != 'INC':
        m['r_rp99'] = round(m['rp99'] / b['rp99'], 2) if b['rp99'] else None
        m['r_rp50'] = round(m['rp50'] / b['rp50'], 2) if b['rp50'] else None
        if m['prog'] and b['prog']:
            m['r_prog'] = round((m['prog'] / b['prog']) if bg == 'maint' else (b['prog'] / m['prog']), 2)
        if m['live'] and b['live']: m['r_live'] = round(m['live'] / b['live'], 2)
        if m['cpu'] and b['cpu']: m['r_cpu'] = round(m['cpu'] / b['cpu'], 2)
    out.append({'bg': bg, 'reg': reg, 'arm': arm, **m})
    print(json.dumps(out[-1]))
