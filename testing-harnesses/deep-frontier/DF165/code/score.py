#!/usr/bin/env python3
"""score.py holdout.jsonl: both phases of each row together; new and the repeated pin (A/A) against the pin"""
import json, math, sys
from collections import defaultdict
g = defaultdict(list)
for l in open(sys.argv[1]):
    d = json.loads(l); g[d["pack_kib"], d["disk_kib"], d["trace"], d["arm"]].append(d)
bad = sum(d["bad"] for v in g.values() for d in v); print("rows", sum(map(len, g.values())), "differing reads", bad)
print("pack disk trace | GETs pin, new/pin, A/A | GET MB new/pin | pages written new/pin | small mean, p95, p99 ms pin>new | cpu new/pin, A/A | peak MB pin>new | RSS MB pin>new | first read after restart ms pin>new")
R = defaultdict(list)
for k in sorted(g):
    if k[3] != "base": continue
    b, n, a = g[k], g[k[:3] + ("new",)], g.get(k[:3] + ("base.aa",))
    s = lambda v, c: sum(d.get(c, 0) for d in v)
    r = {c: s(n, c) / max(s(b, c), 1e-9) for c in ("gets", "get_mb", "disk_writes", "cpu_s")}
    for c in r: R[k[1], c].append(r[c])
    if a: R[k[1], "aa_gets"].append(s(a, "gets") / s(b, "gets")); R[k[1], "aa_cpu"].append(s(a, "cpu_s") / s(b, "cpu_s"))
    lat = " ".join(f"{s(b,'small_'+q)/2:.2f}>{s(n,'small_'+q)/2:.2f}" for q in ("mean", "p95", "p99")) if s(b, "small_n") else f"scan mean {s(b,'scan_mean')/2:.2f}>{s(n,'scan_mean')/2:.2f}"
    mx = lambda v, c: max(d[c] for d in v)
    print(k[0], k[1], k[2], "|", s(b, "gets"), f"{r['gets']:.2f}", f"{s(a,'gets')/s(b,'gets'):.2f}" if a else "-", "|", f"{r['get_mb']:.2f}", "|", f"{r['disk_writes']:.2f}", "|", lat, "|", f"{r['cpu_s']:.2f}",
          f"{s(a,'cpu_s')/s(b,'cpu_s'):.2f}" if a else "-", "|", f"{mx(b,'alloc_peak_mb'):.1f}>{mx(n,'alloc_peak_mb'):.1f}", "|", f"{mx(b,'hwm_kb')/1024:.0f}>{mx(n,'hwm_kb')/1024:.0f}", "|", f"{b[-1]['first_ms']:.1f}>{n[-1]['first_ms']:.1f}")
for k in sorted(R): print(k, "geomean %.3f max %.2f" % (math.exp(sum(map(math.log, map(lambda x: max(x, 1e-9), R[k]))) / len(R[k])), max(R[k])))
