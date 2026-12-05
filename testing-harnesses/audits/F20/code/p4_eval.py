#!/usr/bin/env python3
"""F20 patch 4 verdict as frozen in DECISIONS D12/D12a: the value lane's optimize CPU excess over the unbounded
static lane is at most 60% of its same-binary control's excess at both 8 and 16 MiB, against both static (bin2) and
static3 (bin3), with plans identical to cache-off and exact read-back (verify_4.log). Writes p4-verdict.tsv.
usage: python3 -I p4_eval.py LANES4_DIR DEV_LANES_DIR VERIFY_LOG"""
import csv, json, os, sys
D4, DV, VLOG = sys.argv[1:4]
def tot(path):
    return sum(json.loads(l)["cpu_s"] for l in open(path) if '"optimize"' in l)
def plans(path):
    return {json.loads(l)["epoch"]: json.loads(l).get("plan_sha") for l in open(path) if '"optimize"' in l}
ref = {r: tot(os.path.join(DV, f"lane-{r}.jsonl")) for r in ("static", "static3")}
off = plans(os.path.join(DV, "lane-off.jsonl"))
ver = {}
for line in open(VLOG):
    f = line.rstrip("\n").split("\t")
    if len(f) >= 4:
        ver[f[0]] = dict(x.split("=") for x in (f[1:3] + f[3].split()))
rows, ok_all = [], True
for b in ("8", "16"):
    c, v = f"s4-b{b}", f"s4-b{b}-value"
    tc, tv = tot(os.path.join(D4, f"lane-{c}.jsonl")), tot(os.path.join(D4, f"lane-{v}.jsonl"))
    for r, tr in ref.items():
        xc, xv = tc - tr, tv - tr
        ratio = xv / xc if xc > 0 else float("inf")
        ok = ratio <= 0.60
        ok_all &= ok
        rows.append((f"{b} MiB vs {r}", f"control {tc:.1f} value {tv:.1f} ref {tr:.1f}", f"excess {xc:.1f} -> {xv:.1f}", f"{ratio:.3f}", "ok" if ok else "no"))
    for l in (c, v):
        p = plans(os.path.join(D4, f"lane-{l}.jsonl"))
        same = sum(1 for e in off if p.get(e) == off[e])
        x = ver.get(l, {})
        okv = x.get("read_rc") == "0" and x.get("verify_rc") == "0" and all(x.get(k) == "0" for k in ("mismatch", "read_errors", "state_errors")) and int(x.get("objects", "0")) > 0
        okp = same == len(off) == 24
        ok_all &= okv and okp
        rows.append((f"{l} exact", f"read {x.get('objects')} objects mismatch {x.get('mismatch')} verify_rc {x.get('verify_rc')}", f"plans {same}/{len(off)} same as off", "", "ok" if okv and okp else "no"))
with open(os.path.join(D4, "p4-verdict.tsv"), "w") as f:
    f.write("check\tvalues\texcess_or_plans\tratio\tok\n")
    for r in rows:
        f.write("\t".join(r) + "\n")
    f.write(f"VERDICT\t\t\t\t{'PASS' if ok_all else 'FAIL'}\n")
print(open(os.path.join(D4, "p4-verdict.tsv")).read())
