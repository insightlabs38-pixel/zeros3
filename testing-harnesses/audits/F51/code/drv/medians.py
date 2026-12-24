#!/usr/bin/env python3
"""Median over rounds of per-tenant ops/s and p50/p99 from lat.py summary lines. usage: medians.py SUMMARY"""
import re, sys, statistics, collections
d = collections.defaultdict(lambda: collections.defaultdict(list))
for l in open(sys.argv[1]):
    m = re.search(r'\s(\w+)-\d+\s+(\w+): n=\d+ ops/s=([\d.]+) p50=([\d.]+) p95=[\d.]+ p99=([\d.]+)', l)
    if m:
        arm, t, ops, p50, p99 = m.group(1), m.group(2), *map(float, m.group(3, 4, 5))
        for k, v in (('ops', ops), ('p50', p50), ('p99', p99)):
            d[(arm, t)][k].append(v)
for (arm, t), v in sorted(d.items()):
    print(f'{arm:5} {t:7} ops/s {statistics.median(v["ops"]):7.1f} p50 {statistics.median(v["p50"]):7.1f} p99 {statistics.median(v["p99"]):7.1f} ms  (rounds {len(v["ops"])})')
