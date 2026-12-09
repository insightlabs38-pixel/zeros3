#!/usr/bin/env python3
"""val_eval.py RUNS: applies frozen_validation.RULE (unchanged) to the validation receipts, and prints the same
numbers for the dev families (never counted). Clause a/b/d(read) from TestF25BCold sel/<fam>.s0e0 (DF33 selection)
and sel/<fam>.s1e1 (F25B selection) on the baseline rg store; c/d(cpu) from the full pipeline receipts <fam>.rg
(baseline build) and <fam>.rgp (patched build)."""
import sys, statistics, subprocess, os
R = sys.argv[1]
def kv(l): return dict(x.split("=", 1) for x in l.rstrip("\n").split("\t")[1:] if "=" in x)
def var(p, name="engine"):
    for l in open(p):
        if l.startswith("F25BVAR") and f"variant={name}\t" in l: return kv(l)
def pipe(p):
    phys = None; cpu = None; ok = False
    out = subprocess.run([sys.executable, os.path.join(os.path.dirname(__file__), "costmap.py"), p], capture_output=True, text=True).stdout
    d = kv(out.strip()); phys = int(d["phys"]); ok = d["check"] == "ok"
    for l in open(p):
        if l.startswith("F25STAGE\tcold"): cpu = float(kv(l)["cpu"])
    return phys, cpu, ok
def fam(f):
    a, b = var(f"{R}/sel/{f}.s0e0.txt"), var(f"{R}/sel/{f}.s1e1.txt")
    r = dict(fam=f, cold_df33=int(a["total"]), cold_f25b=int(b["total"]))
    r["vs"] = r["cold_f25b"] / r["cold_df33"]
    r["read_ratio"] = float(b["read4k_warm_us"]) / max(1e-9, float(a["read4k_warm_us"]))
    if os.path.exists(f"{R}/{f}.rgp.txt"):
        p0, c0, ok0 = pipe(f"{R}/{f}.rg.txt"); p1, c1, ok1 = pipe(f"{R}/{f}.rgp.txt")
        r.update(phys_base=p0, phys_patch=p1, phys_ratio=p1 / p0, cold_cpu_ratio=c1 / max(1e-9, c0), checks=ok0 and ok1)
    return r
V = ["v-alpine", "v-pako", "v-flask", "v-xterm", "v-serdejson", "v-pillowbin"]
D = ["d-jquery", "d-lodash", "d-coll", "d-pyreq", "d-gomod", "d-cratesrc", "d-wheelbin", "d-caniuse", "d-esbuild"]
for group, fams in (("validation", V), ("dev", D)):
    rows = []
    for f in fams:
        try: rows.append(fam(f))
        except Exception as e: print(f"F25BVAL\tgroup={group}\tfam={f}\tmissing={type(e).__name__}"); continue
        print("F25BVAL\tgroup=" + group + "\t" + "\t".join(f"{k}={round(v, 4) if isinstance(v, float) else v}" for k, v in rows[-1].items()))
    if group != "validation": continue
    med = statistics.median(r["vs"] for r in rows)
    a = med <= 0.990; b = all(r["vs"] <= 1.005 for r in rows)
    c = sum(r["phys_ratio"] <= 1.0 for r in rows) >= 4 and all(r["phys_ratio"] <= 1.005 for r in rows)
    d = all(r["read_ratio"] <= 1.20 for r in rows) and all(r["cold_cpu_ratio"] <= 1.5 for r in rows)
    print(f"F25BRULE\tfamilies={len(rows)}\tmedian_vs={med:.4f}\ta={a}\tb={b}\tc={c}\td={d}\t(e: tests, reported apart)")
