#!/usr/bin/env python3
"""DF53 frozen rules (FROZEN.md). usage: rules53.py OUT  -> prints rule table, exit 1 on any FAIL."""
import glob, json, math, re, statistics as st, sys
out = sys.argv[1]; fams = sys.argv[2].split() if len(sys.argv) > 2 else ["three", "vue", "chart.js", "d3", "handlebars"]
def kv(line): return dict(x.split("=", 1) for x in line.split("\t")[1:] if "=" in x)
def gm(xs): return math.exp(sum(math.log(x) for x in xs) / len(xs))
res = []; ok_all = True
def rule(name, ok, detail):
    global ok_all; ok_all &= ok; res.append(f"{name}\t{'PASS' if ok else 'FAIL'}\t{detail}")
lab = {}; exact = True; notes = []
for f in fams:
    for a in ("base", "cand"):
        for p in sorted(glob.glob(f"{out}/lab-{f}-{a}-r*.log")):
            t = open(p).read(); ru = kv(open(p[:-4] + ".ru").read().strip().replace(" ", "\t").replace("RU", "RU\t", 1))
            m = re.search(r"^DF53OPT\t.*$", t, re.M); w = re.search(r"^DF53WARM\t.*$", t, re.M)
            if not m or not w or "--- FAIL" in t or "\nPASS" not in t:
                exact = False; notes.append(f"{p}: missing/failed"); continue
            d = kv(m.group(0)); d.update({"w" + k: v for k, v in kv(w.group(0)).items()}); d["rss"] = ru["maxrss_mib"]
            lab.setdefault((f, a), []).append(d)
for f in fams:
    outs = {d["outcome"] for a in ("base", "cand") for d in lab.get((f, a), [])} | {d["woutcome"] for a in ("base", "cand") for d in lab.get((f, a), [])}
    if len(outs) != 2 and len(outs) != 1: exact = False; notes.append(f"{f}: outcomes {outs}")
    for a in ("base", "cand"):
        if len(lab.get((f, a), [])) != 3: exact = False; notes.append(f"{f} {a}: {len(lab.get((f, a), []))} runs")
        if any(d["failed"] != "0" or d["wfailed"] != "0" for d in lab.get((f, a), [])): exact = False
    if {d["outcome"] for d in lab.get((f, "base"), [])} != {d["outcome"] for d in lab.get((f, "cand"), [])}: exact = False; notes.append(f"{f}: first-pass outcome differs")
    if {d["woutcome"] for d in lab.get((f, "base"), [])} != {d["woutcome"] for d in lab.get((f, "cand"), [])}: exact = False; notes.append(f"{f}: warm outcome differs")
syn = {}
for p in glob.glob(f"{out}/*-*-*-r*.json"):
    lane, spec, a, r = re.match(r".*/(syn|p1|ml)-(\S+)-(base|cand)-r(\d)\.json", p).groups()
    j = json.load(open(p)); syn.setdefault((lane, spec, a), []).append(j)
    if not j["ok"]: exact = False; notes.append(f"{p}: not ok")
for (lane, spec, a), js in syn.items():
    if a == "base" and {j["outcome"] for j in js} != {j["outcome"] for j in syn.get((lane, spec, "cand"), [])}: exact = False; notes.append(f"{lane} {spec}: outcome differs")
rule("R1 exactness", exact, "; ".join(notes) or "all outcomes equal, deep verify and reads PASS")
def ratio(f, key):
    b = st.median(float(d[key]) for d in lab[(f, "base")]); c = st.median(float(d[key]) for d in lab[(f, "cand")]); return c / b
def table(key):
    return {f: ratio(f, key) for f in fams if (f, "base") in lab and (f, "cand") in lab}
cpu = table("cpu"); wall = table("wall"); rss = table("rss"); store = table("store"); wcpu = table("wcpu")
fmt = lambda d: " ".join(f"{k}={v:.3f}" for k, v in d.items())
rule("R2 first-pass optimize CPU", bool(cpu) and gm(cpu.values()) <= 0.90 and max(cpu.values()) <= 1.03, f"geomean {gm(cpu.values()):.3f}; {fmt(cpu)}")
rule("R3 first-pass optimize wall", bool(wall) and gm(wall.values()) <= 0.95 and max(wall.values()) <= 1.05, f"geomean {gm(wall.values()):.3f}; {fmt(wall)}")
srss = {}; scpu = {}
for (lane, spec, a), js in syn.items():
    if a != "base" or (lane, spec, "cand") not in syn: continue
    cs = syn[(lane, spec, "cand")]
    scpu[f"{lane}:{spec}"] = st.median(j["user"] + j["sys"] for j in cs) / st.median(j["user"] + j["sys"] for j in js)
    srss[f"{lane}:{spec}"] = st.median(j["maxrss_kib"] for j in cs) / st.median(j["maxrss_kib"] for j in js)
allrss = list(rss.values()) + list(srss.values())
rule("R4 peak RSS", bool(allrss) and max(allrss) <= 1.05 and gm(allrss) <= 1.00, f"geomean {gm(allrss):.3f}; {fmt(rss)} {fmt(srss)}")
rule("R5 synthetic DF39 lanes CPU", bool(scpu) and gm(scpu.values()) <= 0.95 and max(scpu.values()) <= 1.03, f"geomean {gm(scpu.values()):.3f}; {fmt(scpu)}")
rule("R6 store bytes", bool(store) and max(abs(v - 1) for v in store.values()) <= 0.002, fmt(store))
rule("R7 warm second pass CPU", bool(wcpu) and max(wcpu.values()) <= 1.05, f"geomean {gm(wcpu.values()):.3f}; {fmt(wcpu)}")
print("\n".join(res)); sys.exit(0 if ok_all else 1)
