#!/usr/bin/env python3
"""F19 per-family table: for each family group and lane, the CDC-only and optimize drain results, the retained
fraction of the deferred optimize benefit, write-time action CPU, drain optimize CPU, read-back status.
usage: python3 -I fam_table.py RAW_DIR TAG"""
import json, sys
from collections import defaultdict
RAW, TAG = sys.argv[1:3]
fin, opt, bad = {}, {}, defaultdict(int)
for l in open(f"{RAW}/fam-drain-{TAG}.jsonl"):
    r = json.loads(l)
    if r.get("phase") == "verify": fin[(r["label"], r["mode"])] = r["alloc"]
    if r.get("phase") == "authority": opt[r["label"]] = (r["cpu_s"], (r.get("report") or {}).get("applied"))
    if r.get("phase") == "readtest" and r["rc"] != 0: bad[r["label"]] += 1
    if r.get("kind") == "F19_READ" and (r["mismatch"] or r["read_errors"] or r["state_errors"]): bad[r["label"].rsplit(":", 1)[0]] += 1
act, gated, enc = defaultdict(float), defaultdict(int), defaultdict(int)
for l in open(f"{RAW}/fam-trace-{TAG}.jsonl"):
    r = json.loads(l)
    if r["kind"] == "F19_SUMMARY": act[r["lane"]] = r["act_cpu_s"]
    if r.get("gated"): gated[r["lane"]] += 1
groups = sorted({k[0].split(":")[0] for k in fin})
print("group\tlane\tS_noopt\tS_full\tretained_pct\tfull_vs_Sopt_pct\tact_cpu_s\tdrain_opt_cpu_s\tdrain_applied\tgated\tread_bad")
for g in groups:
    S0, Sopt = fin.get((g + ":cdc", "noopt")), fin.get((g + ":cdc", "full"))
    for lane in ("cdc", "ard", "ardg", "ardstar", "ardstarg", "fwd", "epoch", "ardlin"):
        L = g + ":" + lane
        if (L, "noopt") not in fin: continue
        n, f = fin[(L, "noopt")], fin.get((L, "full"))
        ret = 100 * (S0 - n) / (S0 - Sopt) if S0 and Sopt and S0 != Sopt else float("nan")
        fv = 100 * (f - Sopt) / Sopt if f and Sopt else float("nan")
        oc, ap = opt.get(L, (float("nan"), None))
        print(f"{g}\t{lane}\t{n}\t{f}\t{ret:.1f}\t{fv:+.2f}\t{act[L]:.1f}\t{oc:.1f}\t{ap}\t{gated[L]}\t{bad[L]}")
