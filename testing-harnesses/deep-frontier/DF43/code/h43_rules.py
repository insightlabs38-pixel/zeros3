#!/usr/bin/env python3
"""Apply FROZEN.md rules R1-R8 to raw/h43. usage: h43_rules.py RAWDIR"""
import glob, json, math, os, re, statistics as st, sys
d = sys.argv[1]
runs = {}
for f in glob.glob(os.path.join(d, "*.json")):
    r = json.load(open(f))
    lane, arm, spec, rep = re.match(r"(\w+)-(inc|cand)-([\d,]+)-r(\d+)\.json", os.path.basename(f)).groups()
    runs.setdefault((lane, spec), {}).setdefault(arm, []).append(r)
gm = lambda xs: math.exp(sum(math.log(x) for x in xs) / len(xs))
med = lambda rs, f: st.median(f(r) for r in rs)
opt = lambda r: r["phases"]["optimize"]
cpu = lambda r: r["user"] + r["sys"]
rss = lambda r: r["maxrss_kib"]
other = lambda r: sum(v for k, v in r["phases"].items() if k != "optimize")
out, ok = [], {}
fails = open(os.path.join(d, "failures.txt")).read() if os.path.exists(os.path.join(d, "failures.txt")) else ""
r1 = not fails and all(r["ok"] for v in runs.values() for a in v.values() for r in a)
for (lane, spec), v in sorted(runs.items()):
    outs = {a: {r["outcome"] for r in v[a]} for a in v}
    same = len(outs["inc"] | outs["cand"]) == 1
    r1 = r1 and same
    out.append(f"{lane} {spec}: n={len(v['inc'])}/{len(v['cand'])} outcome_equal={same} " + " ".join(
        f"{n}={med(v['cand'], f) / med(v['inc'], f):.3f}" for n, f in (("opt", opt), ("cpu", cpu), ("rss", rss), ("other", other))))
merge_rows = []
for f in sorted(glob.glob(os.path.join(d, "merge-*.txt"))):
    for l in open(f):
        p = l.split()
        if len(p) == 9 and p[0].isdigit():
            merge_rows.append(p)
            r1 = r1 and p[8] == "true"
ok["R1"] = r1 and len(merge_rows) > 0
main = [v for (l, s), v in runs.items() if l == "main"]
def ratios(f): return [med(v["cand"], f) / med(v["inc"], f) for v in main]
ro, rc, rr, rh = ratios(opt), ratios(cpu), ratios(rss), ratios(other)
ok["R2"] = gm(ro) <= 0.85 and max(ro) <= 1.00
ok["R3"] = gm(rc) <= 0.92 and max(rc) <= 1.00
ok["R4"] = gm(rr) <= 0.95 and max(rr) <= 1.05
ok["R5"] = gm(rh) <= 1.05
p1 = [v for (l, s), v in runs.items() if l == "p1"][0]
ok["R6"] = med(p1["cand"], opt) / med(p1["inc"], opt) <= 1.00 and med(p1["cand"], rss) / med(p1["inc"], rss) <= 1.05
ml = [v for (l, s), v in runs.items() if l == "ml"][0]
ok["R7"] = med(ml["cand"], cpu) / med(ml["inc"], cpu) <= 1.00 and med(ml["cand"], rss) / med(ml["inc"], rss) <= 1.05
mt = gm([float(p[6]) / float(p[4]) for p in merge_rows]); ma = gm([float(p[7]) / float(p[5]) for p in merge_rows])
e5 = {}
for f in glob.glob(os.path.join(d, "e5-*.txt")):
    arm = "inc" if "-inc-" in f else "cand"
    for l in open(f):
        p = l.split()
        if p and p[0] == "1000000":
            e5.setdefault(arm, []).append((float(p[4]), float(p[7])))
e5t = st.median(x[0] for x in e5["cand"]) / st.median(x[0] for x in e5["inc"])
e5a = st.median(x[1] for x in e5["cand"]) / st.median(x[1] for x in e5["inc"])
ok["R8"] = mt <= 0.5 and ma <= 0.5 and e5t <= 0.5 and e5a <= 0.5
print("\n".join(out))
print(f"main geomeans: opt {gm(ro):.3f} (max {max(ro):.3f}) cpu {gm(rc):.3f} (max {max(rc):.3f}) rss {gm(rr):.3f} (max {max(rr):.3f}) other {gm(rh):.3f}")
print(f"merge lab: {len(merge_rows)} rows, time {mt:.3f}, alloc {ma:.3f}; E5 1e6 merge3 {e5t:.3f}, heap {e5a:.3f}")
for k in sorted(ok):
    print(k, "PASS" if ok[k] else "FAIL")
