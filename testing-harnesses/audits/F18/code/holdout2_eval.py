#!/usr/bin/env python3
"""Evaluate the second holdout (H2) against the rules frozen in HOLDOUT.md (R2-1..R2-5). usage: holdout2_eval.py RAW"""
import collections, json, os, re, sys
RAW = sys.argv[1]; FN = "holdout2.jsonl"
L = collections.OrderedDict()
for line in open(os.path.join(RAW, FN)):
    d = json.loads(line); lab = d.get("label")
    if not lab:
        continue
    e = L.setdefault(lab, {"ok": True, "bad": 0})
    ph = d.get("phase")
    if ph in ("authority:optimize", "gc", "repack", "compact", "verify") and d.get("rc") not in (0, None):
        e["ok"] = False
    if ph == "authority:optimize":
        e["cpu"] = d["cpu_s"]
        j = os.path.join(RAW, f"{FN}.{lab}.optimize.json")
        if os.path.exists(j):
            r = json.load(open(j)); e["obj"] = r["planned"]["objective"]
        s = os.path.join(RAW, f"{FN}.{lab}.optimize.stderr")
        if os.path.exists(s):
            t = open(s).read()
            m = re.search(r"F18_LEVEL parts=(\d+) evals=(\d+) improved=(\d+)", t); e["level"] = m.groups() if m else None
            m = re.search(r"added=(\d+)", t); e["added"] = int(m.group(1)) if m else None
    elif ph == "verify":
        e["final"] = d["alloc_auth"]; e["vok"] = any("OK" in x for x in d.get("verify_tail", []))
    elif ph == "readtest":
        e["rok"] = d.get("rc") == 0
    elif d.get("kind") == "F18_READ":
        e["bad"] += d["mismatch"] + d["read_errors"]
fams = []
for lab in L:
    f = lab.split(":")[0]
    if f not in fams:
        fams.append(f)
print(f"{'lane':22}{'final':>12}{'vs cdc':>8}{'vs def':>8}{'objective':>13}{'opt CPU':>8}{'added':>6}  level (parts, sel, impr)  exact")
for lab, e in L.items():
    e["exact"] = e["ok"] and e.get("vok", False) and e.get("rok", False) and e["bad"] == 0
    f = lab.split(":")[0]; c = L.get(f + ":cdc", {}).get("final"); dfl = L.get(f + ":default", {}).get("final")
    vc = f"{100 * (e['final'] / c - 1):+7.2f}%" if c and e.get("final") else "       -"
    vd = f"{100 * (e['final'] / dfl - 1):+7.2f}%" if dfl and e.get("final") else "       -"
    print(f"{lab:22}{e.get('final', 0):12,}{vc}{vd}{e.get('obj') or 0:13,.0f}{e.get('cpu', 0):8.1f}{str(e.get('added', '-')):>6}  "
          f"{str(e.get('level') or '-'):24} {e['exact']}")
g = lambda f, lane, k: L[f + ":" + lane][k]
allexact = all(e["exact"] for e in L.values())
print(f"\nevery lane verify -deep OK and every object read back exactly: {allexact}")
v = lambda n, ok, d: print(f"{n}: {'PASS' if ok and allexact else 'FAIL'}  {d}")
worst = {lane: max(g(f, lane, "final") / g(f, "default", "final") for f in fams) for lane in ("addroot", "lstart", "both")}
v("R2-1", all(w <= 1.005 for w in worst.values()), "worst final/default: " + ", ".join(f"{k} {w:.4f}" for k, w in worst.items()))
for name, lane in (("R2-2", "lstart"), ("R2-3", "addroot")):
    hit = [f for f in fams if g(f, lane, "final") <= 0.995 * g(f, "default", "final")]
    v(name, len(hit) >= 1, f"{lane} <= 0.995x default in {len(hit)} of {len(fams)}: " +
      ", ".join(f"{f} {100 * (g(f, lane, 'final') / g(f, 'default', 'final') - 1):+.2f}%" for f in fams))
cb, cd = sum(g(f, "both", "cpu") for f in fams), sum(g(f, "default", "cpu") for f in fams)
v("R2-4", cb <= 1.10 * cd, f"both/default optimize CPU {cb:.1f}/{cd:.1f} = {cb / cd:.3f}x")
fb, fd = sum(g(f, "both", "final") for f in fams), sum(g(f, "default", "final") for f in fams)
v("R2-5", fb <= fd, f"both/default final {fb:,}/{fd:,} = {fb / fd:.4f}")
