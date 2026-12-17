#!/usr/bin/env python3
"""Evaluates FROZEN.md rules R1-R7 on raw/h50. usage: python3 -I h50_rules.py RAW/h50"""
import json, math, statistics, sys, os, re
D = sys.argv[1]
reps = [json.load(open(f"{D}/rep{r}.json")) for r in range(3) if os.path.exists(f"{D}/rep{r}.json")]
logs = "".join(open(f"{D}/rep{r}.log").read() for r in range(3) if os.path.exists(f"{D}/rep{r}.log"))
out, ok = [], True
def rule(name, passed, detail):
    global ok
    ok = ok and passed
    out.append(f"{name}\t{'PASS' if passed else 'FAIL'}\t{detail}")
fams = ["H1-cdc-mixed", "H2-xd-text", "H3-scan", "H4-large"]
r1 = len(reps) == 3 and "R1:" not in logs and "--- FAIL" not in logs and "chunk cache holds" not in logs and "manifest cache holds" not in logs
rule("R1 exactness/oracle/verify", r1, f"{len(reps)} reps; failures in logs: {logs.count('--- FAIL')}")
def tot(f, arm, k): return sum(r[f][arm][k] for r in reps)
def pooled(f, arm, p):
    v = sorted(x for r in reps for x in r[f][arm]["lat_us"]); return v[min(len(v) - 1, int(p * len(v)))]
ratios = {f: tot(f, "candidate", "read_cpu_s") / tot(f, "control", "read_cpu_s") for f in fams}
hot = ["H1-cdc-mixed", "H2-xd-text", "H4-large"]
gm = math.exp(sum(math.log(ratios[f]) for f in hot) / len(hot))
rule("R2 hot read CPU", gm <= 0.85 and all(ratios[f] <= 0.95 for f in hot), f"geomean {gm:.3f}; " + ", ".join(f"{f} {ratios[f]:.3f}" for f in hot))
p99 = {f: pooled(f, "candidate", .99) / pooled(f, "control", .99) for f in fams}
rule("R3 hot p99", all(p99[f] <= 1.0 for f in hot), ", ".join(f"{f} {pooled(f,'control',.99):.0f}->{pooled(f,'candidate',.99):.0f} us ({p99[f]:.3f})" for f in hot))
d3 = [r["H3-scan"]["candidate"]["read_cpu_s"] - r["H3-scan"]["control"]["read_cpu_s"] for r in reps]
rule("R4 neutral H3", ratios["H3-scan"] <= 1.05 or all(abs(x) <= 0.030 for x in d3), f"ratio {ratios['H3-scan']:.3f}; per-rep diff s {[round(x,3) for x in d3]}")
r5 = []
for f in fams:
    c = statistics.median(x for r in reps for x in r[f]["candidate"]["prune_cpu_ms"]); b = statistics.median(x for r in reps for x in r[f]["control"]["prune_cpu_ms"])
    r5.append((f, b, c, c <= b + 2.0))
rule("R5 purge cost", all(x[3] for x in r5), ", ".join(f"{f} {b:.2f}->{c:.2f} ms" for f, b, c, _ in r5))
mem_ok, det = True, []
for f in fams:
    for r in reps:
        for arm in ("control", "candidate"):
            cb = r[f][arm]["cache_bytes"]
            if cb["manifest"] > cb["manifest_budget"] or cb["chunk"] > cb["chunk_budget"] or cb["prog_budget"] and cb["prog"] > cb["prog_budget"]:
                mem_ok = False
    a = tot(f, "candidate", "read_alloc_bytes") / tot(f, "control", "read_alloc_bytes")
    det.append(f"{f} alloc {a:.3f}"); mem_ok = mem_ok and a <= 1.05
rule("R6 memory", mem_ok, ", ".join(det))
s7 = open(f"{D}/r7/summary.txt").read() if os.path.exists(f"{D}/r7/summary.txt") else ""
def row(v):
    m = re.search(rf"^{v}\s+P hits/misses (\d+)/(\d+).*equal=(True|False)", s7, re.M); return m and (int(m[1]), int(m[2]), m[3] == "True")
A = re.search(r"^A-warm\s+P hits/misses (\d+)/(\d+)", s7, re.M)
a2, m, mr = row("A2"), row("M"), row("MR")
r7 = bool(A and a2 and m and mr) and m[0] == 0 and m[2] and a2[0] == int(A[2]) and a2[2] and mr[0] == 0 and mr[2]
rule("R7 source guard", r7, f"A misses {A and A[2]}; A2 {a2}; M {m}; MR {mr}")
if all("H5-xd-churn" in r for r in reps) and reps:
    h5 = tot("H5-xd-churn", "candidate", "read_cpu_s") / tot("H5-xd-churn", "control", "read_cpu_s")
    rule("R8 churn H5 (h50b)", h5 <= 1.05, f"read CPU ratio {h5:.3f}; p99 {pooled('H5-xd-churn','control',.99):.0f}->{pooled('H5-xd-churn','candidate',.99):.0f} us")
out.append(f"OVERALL\t{'PASS' if ok else 'FAIL'}")
print("\n".join(out))
