#!/usr/bin/env python3
"""Summarise calibration stability: per fact, value in each calibration file and CV across the A/A set.
usage: summarize_calib.py CALIB_DIR > calib_summary.tsv"""
import json, sys, glob, os, statistics as st
D = {}
for p in sorted(glob.glob(os.path.join(sys.argv[1], '*.json'))):
    d = json.load(open(p)); lab = os.path.basename(p)[:-5]; v = {}
    for f in d['fits']:
        v[f"{f['name']}/{f['class']} ns/B"] = f['slope_ns_per_byte']
        if f.get('ratio'): v[f"{f['name']}/{f['class']} ratio"] = f['ratio']
    for x in d['dists']:
        v[f"{x['name']} p50 us"] = x['p50_us']; v[f"{x['name']} p99 us"] = x['p99_us']
    for s in d['scale']:
        for n, m in zip(s['procs'], s['mb_per_s']): v[f"scale {s['name']} {n}p MB/s"] = m
    for k, x in d['memory'].get('chase_ns_by_ws', {}).items(): v[f"chase {k} ns"] = x
    for k, x in d['memory'].get('copy_gbps_by_ws', {}).items(): v[f"copy {k} GB/s"] = x
    c = d['calibration_cost']; v['cost wall s'] = c['wall_s']; v['cost cpu s'] = c['cpu_s']; v['cost peak MiB'] = c['peak_rss_mib']
    v['host gomaxprocs'] = d['host']['gomaxprocs']; v['host quota'] = d['host']['cgroup_cpu_quota']
    D[lab] = v
labs = list(D); aa = [l for l in labs if l.startswith('aa-')]
keys = sorted({k for v in D.values() for k in v})
print('fact\tAA_mean\tAA_cv_pct\t' + '\t'.join(labs))
for k in keys:
    xs = [D[l][k] for l in aa if k in D[l]]
    m = st.mean(xs) if xs else float('nan')
    cv = (st.pstdev(xs) / m * 100) if len(xs) > 1 and m else float('nan')
    print(f"{k}\t{m:.4g}\t{cv:.1f}\t" + '\t'.join(f"{D[l][k]:.4g}" if k in D[l] else '' for l in labs))
