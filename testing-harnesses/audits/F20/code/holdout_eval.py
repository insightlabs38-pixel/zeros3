#!/usr/bin/env python3
"""F20 holdout verdicts, exactly as frozen in HOLDOUT.md (H1-H9). Reads analyze.py's epochs.tsv and lanes.tsv, the
lanes' pclogs (canary failures and purges per pass) and verify_h.log (read-back and verify -deep) in HOLDOUT_DIR.
An epoch whose saving (off-cur - static3) is under 2 CPU-s is NOT_DISCRIMINATING for H1, H2, H6 and H7. A
hypothesis over several epochs is FAIL if any discriminating epoch fails, PASS if every discriminating epoch passes
(and there is at least one), else NOT_DISCRIMINATING. Writes holdout-verdicts.tsv in HOLDOUT_DIR.
usage: python3 -I holdout_eval.py HOLDOUT_DIR [VERIFY_LOG]"""
import collections, csv, os, re, sys
D = sys.argv[1]
VLOG = sys.argv[2] if len(sys.argv) > 2 else os.path.join(os.path.dirname(D.rstrip("/")), "verify_h.log")
cpu = collections.defaultdict(dict)
for r in csv.DictReader(open(os.path.join(D, "epochs.tsv")), delimiter="\t"):
    cpu[r["lane"]][int(r["epoch"])] = float(r["opt_cpu_s"])
lanes = {r["lane"]: r for r in csv.DictReader(open(os.path.join(D, "lanes.tsv")), delimiter="\t")}
sav = {e: cpu["off-cur"][e] - cpu["static3"][e] for e in cpu["off-cur"]}
exc = lambda l, e: cpu[l][e] - cpu["static3"][e]
rows = []

def judge(hid, checks):
    """checks: list of (label, saving or None, ok bool)"""
    disc = [(lab, ok) for lab, s, ok in checks if s is None or s >= 2]
    nd = [lab for lab, s, ok in checks if s is not None and s < 2]
    v = "NOT_DISCRIMINATING" if not disc else ("FAIL" if any(not ok for _, ok in disc) else "PASS")
    rows.append((hid, v, "; ".join(f"{lab}:{'ok' if ok else 'no'}" + ("(ND)" if lab in nd else "") for lab, s, ok in checks)))

def ep(l, e, cmp, frac):
    s = sav[e]; x = exc(l, e); r = x / s if s else float("inf")
    ok = r >= frac if cmp == ">=" else r <= frac
    return (f"{l}@{e} excess {x:.1f}/saving {s:.1f}={r:.2f}", s, ok)

judge("H1", [ep("cur", e, ">=", 0.5) for e in (6, 9, 12, 18)])
tot = lambda l: sum(cpu[l].values())
judge("H2", [ep("sem3", e, "<=", 0.25) for e in (6, 9, 12)] +
      [(f"sem3 total {tot('sem3'):.1f} <= 0.85 x cur {tot('cur'):.1f} ({tot('sem3') / tot('cur'):.3f})", None,
        tot("sem3") <= 0.85 * tot("cur"))])
judge("H3", [ep("sem3", 15, ">=", 0.5)])
judge("H4", [(f"{l} canary_failed {lanes[l]['canary_failed']} (checked {lanes[l]['canary_checked']})", None,
              int(lanes[l]["canary_failed"]) == 0) for l in ("sem3", "sem3-ret")])
# H5: per pass epoch, canary failures and purges in sem3-m1's pclog
cf, pu = collections.Counter(), collections.Counter()
epn = None
for line in open(os.path.join(D, "pclog-sem3-m1.txt")):
    f = line.split()
    if not f:
        continue
    if f[0] == "pass":
        epn = int(f[2])
    elif f[0] == "cfail":
        cf[epn] += 1
    elif f[0] == "purge":
        pu[epn] += 1
judge("H5", [(f"sem3-m1@{e} cfail {cf[e]} purge {pu[e]}", None, cf[e] >= 1 and pu[e] >= 1) for e in (15, 18)])
judge("H6", [ep(l, 18, "<=", 0.25) for l in ("cur-ret", "sem3-ret")] + [ep(l, 18, ">=", 0.5) for l in ("cur", "sem3")])
judge("H7", [ep("cur-repro", e, "<=", 0.25) for e in (6, 9)] + [ep("cur-repro", 12, ">=", 0.5)])
# H8
ver = {}
for line in open(VLOG):
    f = line.rstrip("\n").split("\t")
    if len(f) < 4:
        continue
    kv = dict(x.split("=") for x in (f[1:3] + f[3].split()))
    ver[f[0]] = kv
h8 = []
for l in ("off-cur", "static3", "cur", "cur-ret", "sem3", "sem3-ret", "sem3-m1", "cur-repro", "static-noprune"):
    v = ver.get(l)
    ok = v is not None and v["read_rc"] == "0" and v["verify_rc"] == "0" and all(v[k] == "0" for k in ("mismatch", "read_errors", "state_errors")) and int(v["objects"]) > 0
    h8.append((f"{l} read {v and v['objects']} objects mismatch {v and v['mismatch']} verify_rc {v and v['verify_rc']}", None, ok))
for l in ("static3", "cur", "cur-ret", "sem3", "sem3-ret", "cur-repro"):
    r = lanes[l]
    h8.append((f"{l} plans {r['plan_same_as_off-cur']}/{r['plan_epochs']} same as off-cur", None,
               r["plan_same_as_off-cur"] == r["plan_epochs"] and int(r["plan_epochs"]) == 24))
judge("H8", h8)
a_np, a_s3 = int(lanes["static-noprune"]["alloc_final"]), int(lanes["static3"]["alloc_final"])
judge("H9", [(f"static-noprune alloc {a_np} >= static3 {a_s3} - 1% ({a_np / a_s3:.4f})", None, a_np >= 0.99 * a_s3),
             (f"static-noprune epoch-19 CPU {cpu['static-noprune'][19]:.1f} >= static3 {cpu['static3'][19]:.1f}", None,
              cpu["static-noprune"][19] >= cpu["static3"][19])])
with open(os.path.join(D, "holdout-verdicts.tsv"), "w") as f:
    f.write("hypothesis\tverdict\tchecks\n")
    for r in rows:
        f.write("\t".join(r) + "\n")
print(open(os.path.join(D, "holdout-verdicts.tsv")).read())
print("saving per epoch:", {e: round(s, 1) for e, s in sorted(sav.items())})
