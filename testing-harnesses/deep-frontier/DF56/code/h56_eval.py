#!/usr/bin/env python3
"""Evaluate h56 receipts against the frozen rules (LEDGER 'frozen h56')."""
import json, sys, statistics as st, os, glob
d = sys.argv[1]
runs = {}
for line in open(os.path.join(d, "put.jsonl")):
    r = json.loads(line)
    c, rep, arm = r["label"].split("-")
    ph = r["phases"]
    puts = [p for p in ph if p["phase"].startswith("put")]
    drains = [p for p in ph if p["phase"] == "drain-syncfs"]
    first = puts[0]
    # first put phase (+ its drain) for the per-op metrics; h3 uses put-v0 as frozen
    i = ph.index(first)
    dr = ph[i + 1] if i + 1 < len(ph) and ph[i + 1]["phase"] == "drain-syncfs" else {"disk": {}}
    n = first["ops"]
    m = dict(bytes=(first["disk"]["SectorsW"] + dr["disk"].get("SectorsW", 0)) * 512 / n,
             writes=(first["disk"]["Writes"] + dr["disk"].get("Writes", 0)) / n,
             p50=first["lat_ms"]["p50"], p99=first["lat_ms"]["p99"],
             wall=sum(p["wall_s"] for p in puts), ok=r["verify"].get("bad", 1) == 0 and r["verify"].get("errors", 1) == 0)
    runs.setdefault((c, arm), []).append(m)
ver = {}
vf = os.path.join(d, "verify.jsonl")
if os.path.exists(vf):
    for line in open(vf):
        r = json.loads(line.replace(":.", ":0.")); c, rep, arm = r["label"].split("-")
        ver.setdefault(arm, []).append(r["verify_wall_s"])
med = lambda c, a, k: st.median(x[k] for x in runs[(c, a)])
rows, verdict = [], []
print("cohort arm   bytes/op  writes/op  p50ms  p99ms  wall_s  (median of %s)" % ",".join(str(len(v)) for v in list(runs.values())[:1]))
for c in ["h1c1", "h1c16", "h2", "h3", "h4"]:
    for a in ["df55", "split", "txn"]:
        if (c, a) in runs:
            print(f"{c:6s} {a:5s} {med(c,a,'bytes'):9.0f} {med(c,a,'writes'):9.2f} {med(c,a,'p50'):6.3f} {med(c,a,'p99'):6.3f} {med(c,a,'wall'):7.3f}")
def rule(name, ok, detail):
    verdict.append((name, ok)); print(f"{name}: {'PASS' if ok else 'FAIL'} {detail}")
allok = all(m["ok"] for v in runs.values() for m in v)
fails = open(os.path.join(d, "fail.txt")).read() if os.path.exists(os.path.join(d, "fail.txt")) else ""
deep = sorted(glob.glob(os.path.join(d, "deep-*.txt")))
rule("R1", allok and not fails and len(deep) == 15, f"runs ok={allok} deep files={len(deep)} deep fails={fails.strip() or 'none'}")
r2 = {c: med(c, "txn", "bytes") / med(c, "df55", "bytes") for c in ["h1c1", "h1c16", "h2", "h3"]}
rule("R2", all(v <= 0.80 for v in r2.values()), " ".join(f"{c}={v:.3f}" for c, v in r2.items()))
p50 = med("h1c1", "txn", "p50") / med("h1c1", "df55", "p50")
p99 = {c: med(c, "txn", "p99") / med(c, "df55", "p99") for c in ["h1c1", "h1c16", "h2", "h3", "h4"]}
rule("R3", p50 <= 0.95 and all(v <= 1.25 for v in p99.values()), f"p50 h1c1={p50:.3f}; p99 " + " ".join(f"{c}={v:.3f}" for c, v in p99.items()))
r4 = {c: med(c, "txn", "wall") / med(c, "df55", "wall") for c in ["h1c1", "h1c16", "h2", "h3", "h4"]}
rule("R4", all(v <= 1.05 for v in r4.values()), " ".join(f"{c}={v:.3f}" for c, v in r4.items()))
r5 = {c: med(c, "split", "bytes") / med(c, "df55", "bytes") for c in ["h1c1", "h1c16", "h2"]}
rule("R5", all(abs(v - 1) <= 0.10 for v in r5.values()), " ".join(f"{c}={v:.3f}" for c, v in r5.items()))
if ver:
    vt, vd = st.median(ver["txn"]), st.median(ver["df55"])
    rule("R6", vt <= 1.25 * vd + 0.05, f"verify wall txn={vt:.3f}s df55={vd:.3f}s (split={st.median(ver.get('split',[0])):.3f}s)")
print("ALL PASS" if all(ok for _, ok in verdict) else "FAILED: " + ",".join(n for n, ok in verdict if not ok))
