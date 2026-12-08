"""sum52.py BASE.jsonl CAND.jsonl [rules]: per-family medians of cand/base (DF52).
alloc_* = allocated bytes (st_blocks) of the whole store after put / maintenance / cold rebalance;
frame_* = record headers + index bytes of all packs and segments after maintenance."""
import json, statistics as st, sys, math
def load(p):
    out = {}
    for l in open(p):
        r = json.loads(l); out.setdefault(r["family"], []).append(r)
    return out
def alloc(r, ph): return sum(c["alloc"] for c in r[ph]["classes"].values())
def frame(r, ph): x = r[ph]["records"]; return x["RecordHeaders"] + x["IndexBytes"]
M = {"alloc_put": lambda r: alloc(r, "after_put"), "alloc_maint": lambda r: alloc(r, "after_maint"),
     "alloc_cold": lambda r: alloc(r, "after_cold"), "frame_maint": lambda r: frame(r, "after_maint"),
     "put_cpu": lambda r: r["put_cpu_s"], "maint_cpu": lambda r: r["maint_cpu_s"], "cold_cpu": lambda r: r["cold_cpu_s"],
     "get_p50_maint": lambda r: r["read_after_maint"]["get_p50_us"], "get_p50_cold": lambda r: r["read_after_cold"]["get_p50_us"],
     "open_s_cold": lambda r: r["read_after_cold"]["open_s"]}
b, c = load(sys.argv[1]), load(sys.argv[2])
res = {}
for fam in sorted(set(b) & set(c)):
    res[fam] = {}
    row = [fam, "n=%d/%d" % (len(b[fam]), len(c[fam]))]
    for k, f in M.items():
        mb, mc = st.median(f(r) for r in b[fam]), st.median(f(r) for r in c[fam])
        res[fam][k] = (mb, mc, mc / mb if mb else float("nan"))
        row.append("%s %.4g->%.4g (%.4f)" % (k, mb, mc, mc / mb if mb else float("nan")))
    print(" | ".join(row))
json.dump(res, open(sys.argv[2] + ".summary.json", "w"), indent=1)
