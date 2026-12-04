#!/usr/bin/env python3
"""Evaluate the F18 holdout against the rules frozen in HOLDOUT.md (H-1..H-8). Reads the run_holdout.sh receipts:
whole-store lanes (raw/holdout.jsonl + per-lane optimize reports), per-family V lanes (raw/holdout-fam.jsonl) and the
chain model (raw/chain-model-holdout.jsonl). Prints one table per part and a PASS/FAIL line per rule.
usage: holdout_eval.py RAW_DIR"""
import collections, json, os, sys

RAW = sys.argv[1]
BLOCK = 4096


def lanes(fn):
    L = collections.OrderedDict()
    for line in open(os.path.join(RAW, fn)):
        d = json.loads(line)
        lab = d.get("label")
        if not lab:
            continue
        e = L.setdefault(lab, {"read": {}, "ok": True})
        ph = d.get("phase")
        if ph in ("authority:optimize", "gc", "repack", "compact", "verify") and d.get("rc") not in (0, None):
            e["ok"] = False
        if ph == "authority:optimize":
            e.update(cpu=d["cpu_s"], wall=d["wall_s"], rss=d["maxrss_kb"] / 1024)
            p = os.path.join(RAW, f"{fn}.{lab}.optimize.json")
            if os.path.exists(p):
                r = json.load(open(p))
                pl = r.get("planned", {})
                e.update(changes=len(r.get("changes") or []), planned_bytes=pl.get("bytes"), objective=pl.get("objective"),
                         options=r.get("options"), evals=r.get("evals"), encodes=r.get("encodes"))
        elif ph == "verify":
            e["final"] = d["alloc_auth"]
            e["verify_ok"] = any("result" in t and "OK" in t for t in d.get("verify_tail", []))
        elif ph == "readtest":
            e["read_pass"] = d.get("rc") == 0 and "PASS" in " ".join(d.get("tail", []))
        elif d.get("kind") == "F18_READ":
            a = e["read"].setdefault(d["set"], {"wall_med_s": 0.0, "mismatch": 0, "errors": 0, "objects": 0})
            a["wall_med_s"] += d["wall_med_s"]; a["mismatch"] += d["mismatch"]; a["errors"] += d["read_errors"]
            a["objects"] += d["objects"]
    for e in L.values():
        e["exact"] = e.get("verify_ok", False) and e.get("read_pass", False) and e["ok"] and \
            all(a["mismatch"] == 0 and a["errors"] == 0 for a in e["read"].values())
    return L


def table(L, cdc_label):
    cdc = L[cdc_label]["final"]
    print(f"{'lane':22} {'final':>12} {'vs cdc':>8} {'opt CPU':>8} {'wall':>7} {'RSS MiB':>8} {'chg':>4} {'planned':>11} "
          f"{'objective':>12} {'cur ms':>7} {'hist ms':>8} exact")
    for lab, e in L.items():
        r = e["read"]
        print(f"{lab:22} {e.get('final', 0):12,} {100 * (e.get('final', 0) / cdc - 1):+7.2f}% {e.get('cpu', 0):8.1f} "
              f"{e.get('wall', 0):7.1f} {e.get('rss', 0):8.0f} {e.get('changes', '-')!s:>4} {e.get('planned_bytes') or 0:11,} "
              f"{e.get('objective') or 0:12,.0f} {1000 * r.get('current', {}).get('wall_med_s', 0):7.1f} "
              f"{1000 * r.get('history', {}).get('wall_med_s', 0):8.1f} {e['exact']}")


def verdict(name, ok, detail):
    print(f"{name}: {'PASS' if ok else 'FAIL'}  {detail}")


W = lanes("holdout.jsonl")
print("== whole store"); table(W, "cdc")
F = lanes("holdout-fam.jsonl")
print("\n== per V family"); fams = []
for lab in F:
    f = lab.split(":")[0]
    if f not in fams:
        fams.append(f)
for f in fams:
    table(collections.OrderedDict((k, v) for k, v in F.items() if k.startswith(f + ":")), f + ":cdc")
print()
allexact = all(e["exact"] for e in list(W.values()) + list(F.values()))
print(f"every lane verify -deep OK and every object read back exactly: {allexact}")
g = lambda lab, k: W[lab][k]
same_plan = lambda a, b: g(a, "changes") == g(b, "changes") and g(a, "planned_bytes") == g(b, "planned_bytes")
same_final = lambda a, b: abs(g(a, "final") - g(b, "final")) <= BLOCK
verdict("H-1", same_plan("default", "limoff") and same_final("default", "limoff") and g("default", "cpu") >= 2.0 * g("limoff", "cpu"),
        f"same plan {same_plan('default', 'limoff')}, same final {same_final('default', 'limoff')}, CPU default/limoff "
        f"{g('default', 'cpu'):.1f}/{g('limoff', 'cpu'):.1f} = {g('default', 'cpu') / g('limoff', 'cpu'):.2f}x")
verdict("H-2", same_plan("adapt", "default") and same_final("adapt", "default") and g("adapt", "cpu") <= 1.15 * g("limoff", "cpu")
        and g("adapt", "rss") <= 1.05 * g("limoff", "rss"),
        f"same plan {same_plan('adapt', 'default')}, same final {same_final('adapt', 'default')}, CPU adapt/limoff "
        f"{g('adapt', 'cpu') / g('limoff', 'cpu'):.2f}x, RSS {g('adapt', 'rss'):.0f}/{g('limoff', 'rss'):.0f} MiB = "
        f"{g('adapt', 'rss') / g('limoff', 'rss'):.2f}x")
for lab, cap in (("loc32", 0.75), ("gloc", 0.85)):
    verdict(f"H-3 {lab}", g(lab, "final") <= 1.005 * g("default", "final") and g(lab, "cpu") <= cap * g("limoff", "cpu"),
            f"final/default {g(lab, 'final') / g('default', 'final'):.4f}, CPU/limoff {g(lab, 'cpu') / g('limoff', 'cpu'):.2f} (cap {cap})")
red = g("cdc", "final") - g("default", "final")
for lab in ("est1", "cand1"):
    keep = (g("cdc", "final") - g(lab, "final")) / red
    verdict(f"H-4 {lab}", keep < 0.90, f"keeps {100 * keep:.1f}% of default's reduction ({red:,} B)")
verdict("H-5", g("nextN", "final") <= 0.95 * g("prevN", "final"), f"nextN/prevN {g('nextN', 'final') / g('prevN', 'final'):.3f}")
CM = [json.loads(l) for l in open(os.path.join(RAW, "chain-model-holdout.jsonl")) if l.strip()]
r6 = {c["family"]: c["exact_d2_newest_root"] / c["exact_d2"] for c in CM}
verdict("H-6", bool(r6) and all(v <= 1.03 for v in r6.values()), "newest-root/unconstrained d2: " +
        ", ".join(f"{k} {v:.4f}" for k, v in r6.items()))
gaps = {}
for f in fams:
    a, n = F.get(f + ":addnext4", {}), F.get(f + ":nextN", {})
    if a.get("objective") and n.get("objective"):
        gaps[f] = (a["objective"] - n["objective"]) / a["objective"]
verdict("H-7", any(v >= 0.005 for v in gaps.values()), "gap (addnext4 - nextN)/addnext4: " +
        ", ".join(f"{k} {100 * v:+.2f}%" for k, v in gaps.items()) + f"; families with gap >= 0.5%: "
        f"{sum(v >= 0.005 for v in gaps.values())} of {len(gaps)}")
verdict("H-8", g("union", "final") <= 1.005 * g("default", "final"), f"union/default {g('union', 'final') / g('default', 'final'):.4f}")
