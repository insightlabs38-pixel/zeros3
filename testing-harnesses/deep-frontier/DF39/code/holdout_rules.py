#!/usr/bin/env python3
"""Apply FROZEN.md rules R1-R6 to code/holdout.sh output. usage: holdout_rules.py DIR"""
import glob, math, os, re, statistics as st, sys
d = sys.argv[1]
runs = {}
for f in sorted(glob.glob(os.path.join(d, "*-r*.txt"))):
    arm, spec, r = re.match(r"(inc|cand)-(.+)-r(\d+)\.txt", os.path.basename(f)).groups()
    txt = open(f).read()
    ph = {m[0]: float(m[1]) for m in re.findall(r"phase=(\S+) wall_ms=([\d.]+)", txt)}
    sb = [int(x) for x in re.findall(r"phase=\S+ wall_ms=[\d.]+ store_bytes=(\d+)", txt)]
    rss = re.search(r"peak_rss=(\d+)kB", txt)
    out = re.search(r"outcome=(.*)", txt)
    runs.setdefault(spec, {}).setdefault(arm, []).append(dict(ok="--- PASS: TestDF39IntegratedProfile" in txt, ph=ph,
        store=sb[-1] if sb else None, rss=int(rss[1]) if rss else None, out=out[1].strip() if out else None))
gm = lambda xs: math.exp(sum(map(math.log, xs)) / len(xs))
other = ["put", "overwrite", "get", "range", "maintain", "get-after", "reopen-verify"]
r1 = all(x["ok"] for s in runs.values() for a in s.values() for x in a)
r2, r3, r4, r5, r6 = True, [], [], [], []
print("input     optimize inc/cand ms   ratio  total ratio  rss ratio  other ratio  outcome-equal  store-delta")
for spec in sorted(runs):
    i, c = runs[spec]["inc"], runs[spec]["cand"]
    med = lambda a, f: st.median(f(x) for x in a)
    oi, oc = med(i, lambda x: x["ph"]["optimize"]), med(c, lambda x: x["ph"]["optimize"])
    ti, tc = med(i, lambda x: sum(x["ph"].values())), med(c, lambda x: sum(x["ph"].values()))
    ri, rc = med(i, lambda x: x["rss"]), med(c, lambda x: x["rss"])
    xi, xc = med(i, lambda x: sum(x["ph"][p] for p in other)), med(c, lambda x: sum(x["ph"][p] for p in other))
    outs = {x["out"] for x in i + c}
    sd = abs(med(c, lambda x: x["store"]) - med(i, lambda x: x["store"])) / med(i, lambda x: x["store"])
    same = len(outs) == 1 and sd < 0.001
    r2 &= same
    r3.append(oc / oi); r4.append(tc / ti); r5.append(rc / ri); r6.append(xc / xi)
    print(f"{spec:8} {oi:9.0f} {oc:9.0f}  {oc/oi:6.3f}  {tc/ti:6.3f}      {rc/ri:6.3f}     {xc/xi:6.3f}       {same!s:5} {sorted(outs)[0][:40]}  {sd:.5f}")
res = {"R1 exactness": r1, "R2 same outcome": r2,
       "R3 optimizer time": gm(r3) <= 0.90 and max(r3) <= 1.00, "R4 integrated time": gm(r4) <= 0.95 and max(r4) <= 1.02,
       "R5 memory": max(r5) <= 1.05, "R6 other phases": gm(r6) <= 1.05}
print(f"geomean: optimize {gm(r3):.3f} (max {max(r3):.3f}); total {gm(r4):.3f} (max {max(r4):.3f}); rss max {max(r5):.3f}; other {gm(r6):.3f}")
for k, v in res.items():
    print(k, "PASS" if v else "FAIL")
