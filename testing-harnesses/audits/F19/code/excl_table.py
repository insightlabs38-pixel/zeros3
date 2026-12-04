#!/usr/bin/env python3
"""F19 exploratory arm table: per split and arm, optimize CPU/wall (in process), planned bytes, encodes, final
allocation after the CDC-only drain, read-back totals. usage: python3 -I excl_table.py RAWDIR"""
import json, sys, os
R = sys.argv[1]
for S in ("holdout", "dev"):
    p, q = f"{R}/excl-{S}.jsonl", f"{R}/excl-drain-{S}.jsonl"
    if not os.path.exists(p): continue
    opt, reps = {}, {}
    for r in map(json.loads, open(p)):
        a = r["label"].split("-r")[0]
        reps.setdefault(a, []).append(r["cpu_s"])
        opt.setdefault(a, r)
    fin, bad = {}, {}
    for r in map(json.loads, open(q)) if os.path.exists(q) else []:
        if r.get("phase") == "verify": fin[r["label"]] = (r["alloc"], r["rc"])
        if r.get("kind") == "F19_READ":
            l = r["label"].split(":")[0]; b = bad.setdefault(l, [0, 0])
            b[0] += r["objects"]; b[1] += r["mismatch"] + r["read_errors"] + r["state_errors"]
    base = opt.get("all", {}).get("cpu_s")
    print(f"## {S} (first run of each arm; cpu_runs = every repeat)\narm\tscopes\tcpu_runs\tcpu_s\tvs_all\twall_s\tnodes\tencodes\tplanned_B\tapplied\tfinal_B\tverify_rc\tread_objs\tread_bad")
    for a in ("unscoped", "all", "excl"):
        if a not in opt: continue
        o = opt[a]; rp = o["rep"]; f = fin.get(a, (None, None)); b = bad.get(a, [None, None])
        print(f"{a}\t{o['scopes']}\t{'/'.join(f'{c:.1f}' for c in reps[a])}\t{o['cpu_s']:.1f}\t{o['cpu_s']/base:.2f}\t{o['wall_s']:.1f}\t{rp['nodes']}\t{rp['encodes']}\t{rp['planned']}\t{rp['applied']}\t{f[0]}\t{f[1]}\t{b[0]}\t{b[1]}")
