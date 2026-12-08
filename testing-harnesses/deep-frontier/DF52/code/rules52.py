"""rules52.py BASE.jsonl CAND.jsonl: DF52 frozen rules R1-R7 (FROZEN.md). Prints PASS/FAIL per rule."""
import json, math, statistics as st, sys
def load(p):
    out = {}
    for l in open(p):
        r = json.loads(l); out.setdefault(r["family"], []).append(r)
    return out
b, c = load(sys.argv[1]), load(sys.argv[2])
fams = sorted(set(b) | set(c))
def alloc(r, ph): return sum(x["alloc"] for x in r[ph]["classes"].values())
def med(rs, f): return st.median(f(r) for r in rs)
def gm(xs): return math.exp(sum(math.log(x) for x in xs) / len(xs))
small = ["H52-inc", "H52-tz", "H52-mime", "H52-go"]
ok = {}
# R1 exactness: 3 runs per arm and family, each with verify_deep after put, maintenance and cold
r1 = all(len(b.get(f, [])) == 3 and len(c.get(f, [])) == 3 and all(r[k]["verify_deep"] for r in b[f] + c[f]
         for k in ("read_after_put", "read_after_maint", "read_after_cold")) for f in fams)
ok["R1 exactness"] = (r1, "")
# R2 mechanism: realized saving after maintenance >= 80% of 28 B x records (base after_maint record count), every family
lines, r2 = [], True
for f in fams:
    recs = st.median(sum(r["after_maint"]["records"][k] for k in ("ChunkRecs", "ManifestRecs", "DictRecs")) for r in b[f])
    pred = 28 * recs
    real = med(b[f], lambda r: alloc(r, "after_maint")) - med(c[f], lambda r: alloc(r, "after_maint"))
    r2 &= real >= 0.8 * pred - 8192  # two 4 KiB allocation blocks of slack
    lines.append("%s %d/%d" % (f, real, pred))
ok["R2 saving >= 0.8 x predicted"] = (r2, "; ".join(lines))
# R3 economics: authentic small families aggregate alloc after maintenance <= 0.990, each <= 1.000; after cold each <= 1.000
agg = sum(med(c[f], lambda r: alloc(r, "after_maint")) for f in small) / sum(med(b[f], lambda r: alloc(r, "after_maint")) for f in small)
each = {f: med(c[f], lambda r: alloc(r, "after_maint")) / med(b[f], lambda r: alloc(r, "after_maint")) for f in fams}
cold = {f: med(c[f], lambda r: alloc(r, "after_cold")) / med(b[f], lambda r: alloc(r, "after_cold")) for f in fams}
ok["R3 bytes"] = (agg <= 0.990 and all(v <= 1.0 for v in each.values()) and all(v <= 1.0 for v in cold.values()),
                  "agg %.4f maint %s cold %s" % (agg, {k: round(v, 4) for k, v in each.items()}, {k: round(v, 4) for k, v in cold.items()}))
# R4 CPU geomeans (cand/base medians, all families) <= 1.05 for maintenance, cold and PUT
cpu = {k: gm([med(c[f], lambda r: r[k]) / med(b[f], lambda r: r[k]) for f in fams]) for k in ("maint_cpu_s", "cold_cpu_s", "put_cpu_s")}
ok["R4 CPU"] = (all(v <= 1.05 for v in cpu.values()), str({k: round(v, 4) for k, v in cpu.items()}))
# R5 GET p50 geomean after maintenance and after cold <= 1.05
get = {k: gm([med(c[f], lambda r: r[k]["get_p50_us"]) / med(b[f], lambda r: r[k]["get_p50_us"]) for f in fams]) for k in ("read_after_maint", "read_after_cold")}
ok["R5 GET p50"] = (all(v <= 1.05 for v in get.values()), str({k: round(v, 4) for k, v in get.items()}))
# R6 controls: H52-bin alloc after maintenance and cold <= 1.002; H52-rnd <= 1.000 (both in R3 too)
ok["R6 controls"] = (each["H52-bin"] <= 1.002 and cold["H52-bin"] <= 1.002 and each["H52-rnd"] <= 1.0, "bin %.4f/%.4f rnd %.4f" % (each["H52-bin"], cold["H52-bin"], each["H52-rnd"]))
# R7 cold open time geomean <= 1.10
op = gm([med(c[f], lambda r: r["read_after_cold"]["open_s"]) / med(b[f], lambda r: r["read_after_cold"]["open_s"]) for f in fams])
ok["R7 open"] = (op <= 1.10, "%.4f" % op)
for k, (v, d) in ok.items():
    print("%-32s %s  %s" % (k, "PASS" if v else "FAIL", d))
print("ALL PASS" if all(v for v, _ in ok.values()) else "SOME FAIL")
