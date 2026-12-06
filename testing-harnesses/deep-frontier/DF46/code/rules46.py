#!/usr/bin/env python3
"""DF46 frozen rules (FROZEN.md) over abc.sh receipts.
usage: rules46.py PREFIX   (reads PREFIX-{base,m1,cand}.jsonl and PREFIX-<arm>-<fam>-r<rep>.trace.{cold,life2})"""
import glob, json, math, statistics, sys
P = sys.argv[1]
def load(arm):
    out = {}
    for l in open(f"{P}-{arm}.jsonl"):
        r = json.loads(l); out.setdefault(r["family"], []).append(r)
    return out
A = {a: load(a) for a in ("base", "m1", "cand")}
alloc = lambda c: sum(v["alloc"] for v in c.values())
M = {
    "cold_cpu": lambda r: r["cold_cpu_s"],
    "life_cpu": lambda r: r["life1"]["cpu_s"] + r["life2"]["cpu_s"],
    "alloc_cold": lambda r: alloc(r["after_cold"]["classes"]),
    "alloc_life2": lambda r: alloc(r["life2"]["classes"]),
    "coldpacks_life2": lambda r: r["life2"]["classes"].get("tiers/cold/packs", {}).get("files", 0),
    "get_p50_life2": lambda r: r["read_after_life2"]["get_p50_us"],
    "maint_cpu": lambda r: r["maint_cpu_s"],
    "rebalance_again": lambda r: r["rebalance_again"]["cpu_s"],
    "transported": lambda r: r["life1"]["records_transported"] + r["life2"]["records_transported"],
}
med = lambda arm, fam, m: statistics.median(M[m](r) for r in A[arm][fam])
fams = sorted(A["base"])
gm = lambda xs: math.exp(sum(map(math.log, xs)) / len(xs)) if xs else float("nan")
print("family\t" + "\t".join(f"{m}(base/m1/cand)" for m in M))
for f in fams:
    print(f + "\t" + "\t".join("/".join(f"{med(a, f, m):.4g}" for a in ("base", "m1", "cand")) for m in M))
res = []
def rule(name, ok, detail): res.append(ok); print(f"{name}\t{'PASS' if ok else 'FAIL'}\t{detail}")
n = {a: sum(len(v) for v in A[a].values()) for a in A}
fails = sum(open(f"{P}-{a}.err").read().count("FAIL") for a in A)
rule("R1 exactness", all(n[a] == n["base"] for a in A) and fails == 0, f"runs {n}, harness failures {fails} (every GET by SHA-256, verify -deep at every stage)")
det = []
for f in fams:
    key = f.replace(":", "_").replace("/", "_")
    for st in ("cold", "life2"):
        sets = set()
        for t in sorted(glob.glob(f"{P}-cand-{key}-r*.trace.{st}" if st != "life2" else f"{P}-cand-{key}-r*.trace.life2")):
            sets.add(tuple(sorted(l.split("\t")[2] for l in open(t) if l.startswith("P\ttiers/cold/"))))
        det.append((f, st, len(sets)))
rule("R2 deterministic cold packs (cand, every rep)", all(k == 1 for _, _, k in det), " ".join(f"{f}:{s}={k}" for f, s, k in det))
r3 = [(f, med("cand", f, "life_cpu") / med("base", f, "life_cpu")) for f in fams if med("base", f, "life_cpu") >= 0.5]
rule("R3 repeat cold maintenance CPU geomean <= 0.50, each <= 0.80", gm([x for _, x in r3]) <= 0.50 and all(x <= 0.80 for _, x in r3), f"geomean {gm([x for _, x in r3]):.3f} " + " ".join(f"{f}={x:.3f}" for f, x in r3))
r4 = [(f, med("cand", f, "alloc_life2") / med("base", f, "alloc_life2")) for f in fams]
agg4 = sum(med("cand", f, "alloc_life2") for f in fams) / sum(med("base", f, "alloc_life2") for f in fams)
rule("R4 bytes after repeat maintenance: each <= 1.010, aggregate <= 1.002", all(x <= 1.010 for _, x in r4) and agg4 <= 1.002, f"aggregate {agg4:.4f} " + " ".join(f"{f}={x:.4f}" for f, x in r4))
r5 = [(f, med("cand", f, "cold_cpu") / med("base", f, "cold_cpu")) for f in fams if med("base", f, "cold_cpu") >= 0.5]
rule("R5 first cold placement CPU geomean <= 1.05, each <= 1.15", gm([x for _, x in r5]) <= 1.05 and all(x <= 1.15 for _, x in r5), f"geomean {gm([x for _, x in r5]):.3f} " + " ".join(f"{f}={x:.3f}" for f, x in r5))
r6 = [(f, med("cand", f, "alloc_cold") / med("base", f, "alloc_cold")) for f in fams]
agg6 = sum(med("cand", f, "alloc_cold") for f in fams) / sum(med("base", f, "alloc_cold") for f in fams)
rule("R6 bytes after first cold: each <= 1.010, aggregate <= 1.005", all(x <= 1.010 for _, x in r6) and agg6 <= 1.005, f"aggregate {agg6:.4f} " + " ".join(f"{f}={x:.4f}" for f, x in r6))
r7 = [med("cand", f, "get_p50_life2") / med("base", f, "get_p50_life2") for f in fams]
rule("R7 GET p50 after repeat maintenance geomean <= 1.10", gm(r7) <= 1.10, f"geomean {gm(r7):.3f}")
r8 = [(f, med("cand", f, "coldpacks_life2"), med("base", f, "coldpacks_life2")) for f in fams]
rule("R8 cold packs after repeat maintenance <= base + 2", all(c <= b + 2 for _, c, b in r8), " ".join(f"{f}={c:g}/{b:g}" for f, c, b in r8))
r9 = [med("cand", f, "maint_cpu") / med("base", f, "maint_cpu") for f in fams if med("base", f, "maint_cpu") >= 0.2]
rule("R9 maintenance CPU geomean <= 1.05", gm(r9) <= 1.05, f"geomean {gm(r9):.3f}")
r10 = [(f, med("cand", f, "rebalance_again"), med("base", f, "rebalance_again")) for f in fams]
rule("R10 unchanged rebalance CPU <= 1.25 x base + 0.05 s", all(c <= 1.25 * b + 0.05 for _, c, b in r10), " ".join(f"{f}={c:.3f}/{b:.3f}" for f, c, b in r10))
print("ALL PASS" if all(res) else "NOT ALL PASS")
