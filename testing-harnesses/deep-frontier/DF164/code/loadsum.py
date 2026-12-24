#!/usr/bin/env python3
"""Medians over rounds of TestDF164LabLoad lines; latencies are p50/p95/p99 in ms."""
import sys, json, statistics as st, collections
R = collections.defaultdict(list)
for f in sys.argv[1:]:
    for l in open(f):
        d = json.loads(l); R[d["store"], f"{d['rtt']}/{d['mbit']:g}", d["arm"]].append(d)
print("| store | link | arm | wall s | CPU s | GETs | MB | 4k | 64k | 1m | whole | peak RSS MB |\n|" + "---|" * 12)
m = lambda x, k: st.median(d[k] for d in x)
q = lambda x, k: "/".join(f"{st.median(d[k][i] for d in x if k in d):.3g}" for i in range(3))
for k, x in R.items():
    print(f"| {k[0]} | {k[1]} | {k[2]} | {m(x,'wall_s'):.2f} | {m(x,'cpu_s'):.2f} | {m(x,'gets'):.0f} | {m(x,'wire_mb'):.1f} | {q(x,'4k')} | {q(x,'64k')} | {q(x,'1m')} | {q(x,'whole')} | {m(x,'hwm_mb'):.0f} |")
