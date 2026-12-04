#!/usr/bin/env python3
"""Summarize the cheap assignment rules (F17-002) as mean total over seeds, ratio to the one-COVER pack and share of
the exact assignment's gain over COVER kept. Run from the F17 directory: python3 code/cheap_summary.py > raw/ctx-cheap-summary.tsv"""
import json, collections, statistics as st
ex, cov = {}, {}
for p in ["raw/ctx-solve-v2.jsonl", "raw/holdout/ctx-solve.jsonl"]:
    for l in open(p):
        d = json.loads(l)
        if d["tag"] == "milp": ex[d["family"]] = d["total_model"]
        if d["tag"] == "cover": cov[d["family"]] = d["total_model"]
print("family\trule\tfraction\tmean_total\tmean_vs_cover\tshare_of_exact_gain\ttrial_encodes_per_record\tseeds")
for p, rule in [("raw/ctx-sampled-open.jsonl", "sampled-open"), ("raw/holdout/ctx-sampled-open.jsonl", "sampled-open"),
                ("raw/ctx-encfree.jsonl", "encode-free-full"), ("raw/holdout/ctx-encfree.jsonl", "encode-free-full"),
                ("raw/ctx-encfree.jsonl", "encode-free-sampled-open"), ("raw/holdout/ctx-encfree.jsonl", "encode-free-sampled-open")]:
    g = collections.defaultdict(list)
    for l in open(p):
        d = json.loads(l)
        if d["rule"] == rule: g[(d["family"], d["fraction"])].append(d)
    for (fam, f), v in sorted(g.items()):
        t = st.mean(x["total_model"] for x in v); c, e = cov[fam], ex[fam]
        print(f"{fam}\t{rule}\t{f}\t{t:.0f}\t{t / c:.4f}\t{(c - t) / (c - e):.2f}\t{st.mean(x['trial_encodes_per_record'] for x in v):.1f}\t{len(v)}")
