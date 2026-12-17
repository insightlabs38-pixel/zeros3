#!/usr/bin/env python3
"""Evaluate FROZEN.md rules R1-R7 on h44 receipts: rules44.py base.jsonl cand.jsonl"""
import json, sys, math, statistics as st
def load(p):
    d = {}
    for l in open(p):
        r = json.loads(l); d.setdefault(r["family"], []).append(r)
    return d
B, C = load(sys.argv[1]), load(sys.argv[2])
small = ["H44-svg", "H44-ant", "H44-estk", "synth:30000:768:44"]
ctrl = ["H44-units", "H44-wasm", "H44-rnd"]
alloc = lambda r, k: sum(v["alloc"] for v in r[k]["classes"].values())
med = lambda f, fn: (st.median(fn(x) for x in B[f]), st.median(fn(y) for y in C[f]))
gm = lambda xs: math.exp(sum(map(math.log, xs)) / len(xs))
def ratio(f, fn): b, c = med(f, fn); return c / b
out, ok = [], True
def rule(name, passed, text):
    global ok; ok &= passed; out.append(f"{name}\t{'PASS' if passed else 'FAIL'}\t{text}")
fams = small + ctrl
r1 = all(str(r[s].get("verify_deep")) == "True" for f in fams for r in B[f] + C[f] for s in ("read_after_maint", "read_after_cold"))
rule("R1", r1 and all(len(B[f]) == 3 and len(C[f]) == 3 for f in fams), "verify_deep after maint and cold, 3 reps each arm: " + str({f: (len(B[f]), len(C[f])) for f in fams}))
m = {f: ratio(f, lambda r: r["maint_cpu_s"]) for f in small}
rule("R2", gm(m.values()) <= 0.70 and max(m.values()) <= 0.90, f"geomean {gm(m.values()):.3f} " + " ".join(f"{f}={v:.3f}" for f, v in m.items()))
a = {f: ratio(f, lambda r: alloc(r, "after_maint")) for f in fams}
sb = sum(med(f, lambda r: alloc(r, "after_maint"))[0] for f in small); sc = sum(med(f, lambda r: alloc(r, "after_maint"))[1] for f in small)
rule("R3", max(a.values()) <= 1.005 and sc / sb <= 1.0, f"aggregate small {sc/sb:.4f} " + " ".join(f"{f}={v:.4f}" for f, v in a.items()))
cm = {f: ratio(f, lambda r: r["maint_cpu_s"]) for f in ctrl}
ac = {f: ratio(f, lambda r: alloc(r, "after_cold")) for f in fams}
rule("R4", max(cm.values()) <= 1.10 and all(a[f] <= 1.005 and ac[f] <= 1.005 for f in ctrl), " ".join(f"{f}: cpu {cm[f]:.3f} alloc {a[f]:.4f} cold {ac[f]:.4f}" for f in ctrl))
g = {f: ratio(f, lambda r: r["read_after_maint"]["get_p50_us"]) for f in fams}
h = {f: ratio(f, lambda r: r["read_after_maint"]["head_p50_us"]) for f in fams}
rule("R5", gm(g.values()) <= 1.10 and gm(h.values()) <= 1.10, f"GET geomean {gm(g.values()):.3f} HEAD geomean {gm(h.values()):.3f}; GET " + " ".join(f"{f}={v:.3f}" for f, v in g.items()))
cc = {f: ratio(f, lambda r: r["cold_cpu_s"]) for f in fams}
rule("R6", gm(cc.values()) <= 1.05 and max(ac.values()) <= 1.005, f"cold CPU geomean {gm(cc.values()):.3f}; alloc after cold max {max(ac.values()):.4f}; " + " ".join(f"{f}={v:.3f}" for f, v in cc.items()))
p = {f: ratio(f, lambda r: r["put_cpu_s"]) for f in fams}
rule("R7", gm(p.values()) <= 1.05, f"PUT CPU geomean {gm(p.values()):.3f}")
print("\n".join(out)); print("ALL PASS" if ok else "SOME RULE FAILED")
