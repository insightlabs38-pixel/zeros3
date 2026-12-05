#!/usr/bin/env python3
"""DF40 A/B rules (FROZEN.md): reads OUTDIR/inc.jsonl and OUTDIR/cand.jsonl from ab.sh and prints per-input
medians, candidate/incumbent ratios and the rule verdicts. usage: python3 -I rules.py OUTDIR"""
import json, math, statistics, sys
from collections import defaultdict

out = sys.argv[1]
runs = {"inc": defaultdict(list), "cand": defaultdict(list)}
for arm in runs:
    for line in open(f"{out}/{arm}.jsonl"):
        r = json.loads(line)
        runs[arm][(r["input"].rsplit("/", 1)[-1], r["seed"])].append(r)

def meta(r):  # journal directory (log, ack, checkpoint, history) + manifest bytes
    b = r["bytes"]
    return b.get("journal", 0) + b.get("journal-checkpoint", 0) + r["manifest_bytes"]

metrics = {
    "metadata_bytes": meta,
    "journal_bytes": lambda r: r["bytes"].get("journal", 0) + r["bytes"].get("journal-checkpoint", 0),
    "manifest_bytes": lambda r: r["manifest_bytes"],
    "store_bytes": lambda r: r["bytes"]["total"],
    "reopen_s": lambda r: r["walls"]["reopen"],
    "replay_s": lambda r: r["walls"]["replay"],
    "write_s": lambda r: r["walls"]["ingest"] + r["walls"]["churn"],
    "gc_s": lambda r: r["walls"]["gc"],
    "verify_s": lambda r: r["walls"]["verify"],
    "vmhwm": lambda r: r["vmhwm"],
}
ratios = defaultdict(dict)
inputs = sorted(set(runs["inc"]) & set(runs["cand"]))
print("input\tseed\tmetric\tincumbent\tcandidate\tratio")
for key in inputs:
    for m, f in metrics.items():
        a = statistics.median(f(r) for r in runs["inc"][key])
        b = statistics.median(f(r) for r in runs["cand"][key])
        ratios[m][key] = b / a if a else float("nan")
        per_mut = ""
        if m.endswith("_bytes"):
            n = runs["cand"][key][0]["mutations"]
            per_mut = f"\t({a / n:.1f} -> {b / n:.1f} B/mutation)"
        print(f"{key[0]}\t{key[1]}\t{m}\t{a:.6g}\t{b:.6g}\t{ratios[m][key]:.3f}{per_mut}")

def gm(m): return math.exp(statistics.fmean(math.log(x) for x in ratios[m].values()))
def worst(m): return max(ratios[m].values())

exact = all(r.get("exact") for arm in runs.values() for rs in arm.values() for r in rs)
try:
    failures = open(f"{out}/failures.txt").read().strip()
except FileNotFoundError:
    failures = ""
rules = [
    ("R1 exactness", exact and not failures, f"failures: {failures or 'none'}"),
    ("R2 metadata bytes", gm("metadata_bytes") <= 0.60 and worst("metadata_bytes") <= 0.75,
     f"geomean {gm('metadata_bytes'):.3f} worst {worst('metadata_bytes'):.3f}"),
    ("R3 store bytes", worst("store_bytes") <= 1.00, f"geomean {gm('store_bytes'):.3f} worst {worst('store_bytes'):.3f}"),
    ("R4 reopen", gm("reopen_s") <= 1.00 and worst("reopen_s") <= 1.25, f"geomean {gm('reopen_s'):.3f} worst {worst('reopen_s'):.3f}"),
    ("R5 full replay", gm("replay_s") <= 1.10, f"geomean {gm('replay_s'):.3f} worst {worst('replay_s'):.3f}"),
    ("R6 write path", gm("write_s") <= 1.05, f"geomean {gm('write_s'):.3f} worst {worst('write_s'):.3f}"),
    ("R7 peak memory", gm("vmhwm") <= 1.05 and worst("vmhwm") <= 1.10, f"geomean {gm('vmhwm'):.3f} worst {worst('vmhwm'):.3f}"),
    ("R8 gc incl. seal", gm("gc_s") <= 1.50, f"geomean {gm('gc_s'):.3f} worst {worst('gc_s'):.3f}"),
]
print()
for name, ok, detail in rules:
    print(f"{'PASS' if ok else 'FAIL'}\t{name}\t{detail}")
