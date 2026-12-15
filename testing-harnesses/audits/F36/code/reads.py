#!/usr/bin/env python3
"""Cold-read amplification and latency per (link, workload, arm, read kind).

Each read reopens the store (no memory or disk cache) and reads one current
key whole ('full') or one 64 KiB range at a seeded offset ('range64k').
GETs and GET bytes are counted at the endpoint; overfetch = GET bytes /
bytes asked. Link: c2 = DF80 netproxy process on loopback (category 2),
c3 = in-process pacing in the endpoint middleware (category 3).
"""
import sys, json, collections, statistics as S
rows = [json.loads(l) for l in open(sys.argv[1])]
rows = [r for r in rows if 'Kind' in r]
g = collections.defaultdict(list)
for r in rows:
    _, link, wl = r['Tag'].split(':')
    g[(link, wl, r['Kind'], r['Arm'])].append(r)
def q(v, p):
    v = sorted(v)
    return v[min(len(v) - 1, int(p * len(v)))]
print('| link | workload | kind | arm | reads | GETs/read p50 (max) | overfetch | ms p50 | p95 | p99 | TTFB ms p50 | p95 |')
print('|---|---|---|---|---|---|---|---|---|---|---|---|')
for k in sorted(g):
    v = g[k]
    gets = [r['Gets'] for r in v]
    of = sum(r['GetBytes'] for r in v) / sum(r['Bytes'] for r in v)
    ms = [r['Ms'] for r in v]; tt = [r['TtfbMs'] for r in v]
    print(f"| {k[0]} | {k[1]} | {k[2]} | {k[3]} | {len(v)} | {S.median(gets):g} ({max(gets)}) | {of:.2f} | {S.median(ms):.1f} | {q(ms,.95):.1f} | {q(ms,.99):.1f} | {S.median(tt):.1f} | {q(tt,.95):.1f} |")
