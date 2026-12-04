#!/usr/bin/env python3
"""F19 whole-store summary for one split: final allocation after the CDC-only and optimize drains, retained fraction
of the deferred benefit, write-time action CPU vs the deferred optimize CPU, drain optimize CPU, read-back status,
PUT and action latency percentiles, the CDC-maintained time series per epoch.
usage: python3 -I summarize.py RAW_DIR TAG"""
import json, sys
from collections import defaultdict
RAW, TAG = sys.argv[1:3]
def pct(xs, p):
    xs = sorted(xs); return xs[min(len(xs) - 1, int(p / 100 * len(xs)))] if xs else float("nan")
fin, ocpu, bad, rss = {}, {}, defaultdict(int), {}
for l in open(f"{RAW}/drain-{TAG}.jsonl"):
    r = json.loads(l)
    if r.get("phase") == "verify": fin[(r["label"], r["mode"])] = r["alloc"]
    if r.get("phase") == "authority": ocpu[r["label"]] = r["cpu_s"]; rss[r["label"]] = r["maxrss_kb"]
    if r.get("phase") == "readtest" and r["rc"] != 0: bad[r["label"]] += 1
    if r.get("kind") == "F19_READ" and (r["mismatch"] or r["read_errors"] or r["state_errors"]): bad[r["label"].split(":")[0]] += 1
summ, put, act, gated, ep = {}, defaultdict(list), defaultdict(lambda: defaultdict(list)), defaultdict(int), defaultdict(dict)
for l in open(f"{RAW}/trace-{TAG}.jsonl"):
    r = json.loads(l)
    if r["kind"] == "F19_SUMMARY": summ[r["lane"]] = r
    if r["kind"] == "F19_PUT":
        put[r["lane"]].append(r["put_wall_s"])
        if "act_wall_s" in r: act[r["lane"]][r["fam"]].append(r["act_wall_s"])
        if r.get("gated"): gated[r["lane"]] += 1
ser = defaultdict(dict)
try:
    for l in open(f"{RAW}/series-{TAG}.jsonl"):
        r = json.loads(l)
        if r.get("phase") == "verify":
            L, e = r["label"].split(":"); ser[L][int(e[1:])] = r["alloc"]
except FileNotFoundError:
    pass
S0, Sopt = fin[("cdc", "noopt")], fin[("cdc", "full")]
print(f"## {TAG}: S0 {S0/1e6:.2f} MB, Sopt {Sopt/1e6:.2f} MB, deferred optimize {ocpu['cdc']:.1f} CPU-s (maxrss {rss['cdc']/1024:.0f} MiB)")
print("lane\tnoopt_MB\tretained_pct\tfull_MB\tfull_vs_Sopt_pct\tact_cpu_s\tact_vs_deferred\tdrain_opt_cpu_s\tput_p50_ms\tput_p99_ms\tgated\tread_bad")
for L in summ:
    n, f = fin.get((L, "noopt")), fin.get((L, "full"))
    a = summ[L]["act_cpu_s"]
    print(f"{L}\t{n/1e6:.2f}\t{100*(S0-n)/(S0-Sopt):.1f}\t{f/1e6:.2f}\t{100*(f-Sopt)/Sopt:+.2f}\t{a:.1f}\t{a/ocpu['cdc']:.2f}\t{ocpu.get(L, float('nan')):.1f}"
          f"\t{1e3*pct(put[L],50):.2f}\t{1e3*pct(put[L],99):.2f}\t{gated[L]}\t{bad[L]}")
print("action latency (s): lane fam n p50 p95 max")
for L in act:
    for fam, xs in act[L].items():
        if len(xs) and max(xs) > 0.05: print(f"  {L}\t{fam}\t{len(xs)}\t{pct(xs,50):.2f}\t{pct(xs,95):.2f}\t{max(xs):.2f}")
print("CDC-maintained MB per epoch:")
for L in ser: print(f"  {L}\t" + " ".join(f"{ser[L][e]/1e6:.1f}" for e in sorted(ser[L])))
