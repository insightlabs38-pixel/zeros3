#!/usr/bin/env python3
"""DF41 rule table from an ab_h41.sh output directory. usage: summarize.py OUT"""
import json, math, re, sys, collections
OUT = sys.argv[1]
def lab(l): return l.rsplit(":", 1)  # lane, arm
diag = collections.defaultdict(dict)  # (lane,arm) -> {"incumbent": bytes, "collected": planned bytes}
for l in open(f"{OUT}/diag.txt"):
    m = re.match(r"(\S+) (incumbent|collected) (current|planned|fromCDC): .*bytes=(\d+)", l)
    if not m: continue
    k = tuple(lab(m.group(1)))
    if m.group(2) == "incumbent" and m.group(3) == "current": diag[k]["cur"] = int(m.group(4))
    if m.group(2) == "collected" and m.group(3) == "planned": diag[k]["coll"] = int(m.group(4))
drain = collections.defaultdict(dict); verify = {}
for l in open(f"{OUT}/drain.jsonl"):
    r = json.loads(l); k = tuple(lab(r["label"]))
    if r["phase"] == "hot": drain[k]["hot"] = r["alloc"]
    if r["phase"] == "tier rebalance": drain[k]["cold"] = r["alloc"]
    if r["phase"] == "verify": verify[k] = r.get("tail", [""])[0].endswith("OK") and r["rc"] == 0
rus = {tuple(lab(json.loads(l)["label"])): json.loads(l) for l in open(f"{OUT}/rusage.jsonl")}
rd = collections.defaultdict(lambda: [0, 0, 0, 0])
for l in open(f"{OUT}/read.jsonl"):
    r = json.loads(l)
    if r.get("kind") != "F19_READ": continue
    a = rd[tuple(lab(r["label"]))]; a[0] += r["objects"]; a[1] += r["mismatch"]; a[2] += r["read_errors"]; a[3] += r["state_errors"]
lanes = sorted({k[0] for k in rus})
ok = True
print("lane\tarm\tcur_modeled\tcollected_plan\thot\tcold\tcpu_s\tmaxrss_mb\tverify\tread(obj,mis,err,state)")
for ln in lanes:
    for arm in ("base", "cand"):
        k = (ln, arm); d = diag.get(k, {}); dr = drain.get(k, {}); u = rus.get(k, {})
        print(ln, arm, d.get("cur"), d.get("coll"), dr.get("hot"), dr.get("cold"), round(u.get("cpu_s", 0), 1),
              round(u.get("maxrss_kb", 0) / 1024), verify.get(k), rd[k], sep="\t")
# rules
def mean(xs): return sum(xs) / len(xs) if xs else float("nan")
r1 = all(verify.get(k) for k in rus) and all(rd[k][1] == 0 and rd[k][2] == 0 for k in rus) and \
     all(rd[(ln, "base")][3] == rd[(ln, "cand")][3] for ln in lanes)
print("\nR1 exactness:", "PASS" if r1 else "FAIL")
fam = [ln for ln in lanes if ln.startswith("fam-")]
locked, escaped, regress = [], [], []
for ln in fam:
    b, c = diag[(ln, "base")], diag[(ln, "cand")]
    if b["cur"] > b["coll"] * 1.01:
        locked.append(ln)
        if c["cur"] <= c["coll"] * 1.005: escaped.append(ln)
    if c["cur"] > b["cur"] * 1.005: regress.append(ln)
r2 = "NOT EXERCISED" if not locked and not regress else ("PASS" if set(locked) == set(escaped) and not regress else "FAIL")
print("R2 escape:", r2, "locked", locked, "escaped", escaped, "regressed", regress)
def per(prefix, key, src):
    out = {}
    for ln in lanes:
        if not ln.startswith(prefix): continue
        base = ln.rsplit(":", 1)[0]
        out.setdefault(base, {"base": [], "cand": []})
        for arm in ("base", "cand"):
            v = src(ln, arm)
            if v is not None: out[base][arm].append(v)
    return {k: mean(v["cand"]) / mean(v["base"]) for k, v in out.items() if v["base"] and v["cand"]}
r3 = per("whole:", "hot", lambda ln, a: drain[(ln, a)].get("hot"))
print("R3 whole hot alloc cand/base:", {k: round(v, 4) for k, v in r3.items()}, "PASS" if all(v <= 1.005 for v in r3.values()) else "FAIL")
r4w = per("whole:", "cpu", lambda ln, a: rus[(ln, a)]["cpu_s"])
r4f = per("fam-", "cpu", lambda ln, a: rus[(ln, a)]["cpu_s"])
nonlocked = {k: v for k, v in r4f.items() if not any(l.startswith(k + ":") for l in locked)}
p4 = all(v <= 1.10 for v in r4w.values()) and all(v <= 1.15 for v in nonlocked.values())
print("R4 cpu whole:", {k: round(v, 3) for k, v in r4w.items()}, "fam:", {k: round(v, 3) for k, v in r4f.items()}, "PASS" if p4 else "FAIL")
rs = [rus[(ln, "cand")]["maxrss_kb"] / rus[(ln, "base")]["maxrss_kb"] for ln in lanes]
g = math.exp(mean([math.log(x) for x in rs]))
print("R5 rss geomean %.3f worst %.3f" % (g, max(rs)), "PASS" if g <= 1.05 and max(rs) <= 1.15 else "FAIL")
