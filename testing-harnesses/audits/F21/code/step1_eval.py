#!/usr/bin/env python3
"""F21 step 1 evaluation (the driver's record keys its BASE lane as "base"; the base version comes from ARRIVALS) under the frozen STEP1_RULES.md. Primary measure: store allocation without plan-cache and
remote-cache (m); secondary: payload allocation only (packs, chunks, tier packs; p). Writes step1-arrivals.tsv,
step1-summary.tsv and prints the verdict of both stop-rule clauses for both measures.
usage: python3 -I step1_eval.py STEP1.jsonl ARRIVALS.tsv OUTDIR"""
import csv, json, os, sys
from datetime import datetime, timezone
J, A, OUT = sys.argv[1:4]
NOW = datetime(2026, 12, 5, tzinfo=timezone.utc)
GIB, MONTH_D, R = 2 ** 30, 30.4375, (0.1, 0.5, 2, 10)
ts = lambda s: datetime.fromisoformat(s.replace("Z", "+00:00"))
arr = {(r["package"], r["version"]): r for r in csv.DictReader(open(A), delimiter="\t")}
recs = [j for j in map(json.loads, open(J)) if j.get("ok")]
bad = [j for j in map(json.loads, open(J)) if not j.get("ok")]
rows = []
for j in recs:
    a = arr[(j["package"], j["version"])]
    tb = max(0.0, (ts(a["t_arrival"]) - ts(a["t_prune"])).total_seconds() / 86400)
    ta = ((ts(a["t_arrival_pruned"]) if a["t_arrival_pruned"] else NOW) - ts(a["t_arrival"])).total_seconds() / 86400
    row = dict(package=j["package"], version=j["version"], base=a["base"], live1=j["live1"], live2=j["live2"],
               L_v=j["L_v"], L_all=j["L_all"], L_b=j["L_b"], T_before_d=round(tb, 2), T_after_d=round(ta, 2),
               dcpu_s=round(j["res"]["cpu0"] + j["res"]["cpu1"] - j["base"]["cpu0"] - j["base"]["cpu1"], 3),
               read_bad=j["base"]["read_bad"] + j["res"]["read_bad"] + j["cdc"]["read_bad"],
               read_objects=j["base"]["read_objects"] + j["res"]["read_objects"] + j["cdc"]["read_objects"])
    for m in ("m", "p"):
        b0, b1, r0, r1 = j["base"][m + "0"], j["base"][m + "1"], j["res"][m + "0"], j["res"][m + "1"]
        row.update({f"G_live_{m}": b1 - b0, f"G_nat_{m}": r1 - r0, f"C_{m}": r0 - b0, f"net_after_{m}": b1 - r1,
                    f"G_cdc_{m}": j["cdc"][m + "1"]})
        row[f"bt_{m}"] = ((b1 - r1) * ta - (r0 - b0) * tb) / GIB / MONTH_D
    rows.append(row)
rows.sort(key=lambda r: (r["package"], r["version"]))
cols = list(rows[0])
with open(os.path.join(OUT, "step1-arrivals.tsv"), "w") as f:
    f.write("\t".join(cols) + "\n")
    for r in rows:
        f.write("\t".join(f"{r[c]:.6g}" if isinstance(r[c], float) else str(r[c]) for c in cols) + "\n")

def summ(rs, m):
    s = lambda k: sum(r[k] for r in rs)
    gain = s(f"G_live_{m}") - s(f"G_nat_{m}")
    B = s(f"bt_{m}")
    dcpu_h = s("dcpu_s") / 3600
    return dict(arrivals=len(rs), L_v=s("L_v"), L_all=s("L_all"), G_live=s(f"G_live_{m}"), G_nat=s(f"G_nat_{m}"),
                G_cdc=s(f"G_cdc_{m}"), gain=gain, C=s(f"C_{m}"), net_after=s(f"net_after_{m}"),
                S_Lv=gain / s("L_v") if s("L_v") else 0, S_Glive=gain / s(f"G_live_{m}") if s(f"G_live_{m}") else 0,
                S_Lall=gain / s("L_all"), B_gib_month=B, dcpu_h=dcpu_h, **{f"V_r{r}": r * B - dcpu_h for r in R},
                arrivals_gain_pos=sum(1 for r in rs if r[f"G_live_{m}"] - r[f"G_nat_{m}"] > 16384),
                arrivals_net_pos=sum(1 for r in rs if r[f"net_after_{m}"] > 16384), read_bad=s("read_bad"),
                read_objects=s("read_objects"))
out = []
for m in ("m", "p"):
    for pk in sorted({r["package"] for r in rows}) + ["ALL"]:
        rs = [r for r in rows if pk == "ALL" or r["package"] == pk]
        out.append(dict(measure=m, package=pk, **summ(rs, m)))
cols = list(out[0])
with open(os.path.join(OUT, "step1-summary.tsv"), "w") as f:
    f.write("\t".join(cols) + "\n")
    for o in out:
        f.write("\t".join(f"{o[c]:.6g}" if isinstance(o[c], float) else str(o[c]) for c in cols) + "\n")
for o in out:
    if o["package"] != "ALL":
        continue
    c1 = o["S_Lv"] < 0.01
    c2 = all(o[f"V_r{r}"] <= 0 for r in R)
    print(f"measure={o['measure']} arrivals={o['arrivals']} (failed runs {len(bad)}) S={o['S_Lv']:.4%} of L_v "
          f"({o['S_Glive']:.2%} of G_live, {o['S_Lall']:.4%} of L_all); B={o['B_gib_month']:.4f} GiB-month; "
          f"dCPU={o['dcpu_h']:.4f} h; V={[round(o[f'V_r{r}'], 4) for r in R]}; clause1 NEGATIVE={c1} clause2 NEGATIVE={c2}; "
          f"read_bad={o['read_bad']} of {o['read_objects']}")
