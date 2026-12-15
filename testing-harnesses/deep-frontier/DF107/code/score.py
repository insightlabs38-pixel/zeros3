#!/usr/bin/env python3
"""score.py RAWDIR FAM [ARMS] : per class/pass, median over reps of p50/p99/cpu/hwm per arm, and ratios to arm A.
The A/A spread S is max |log(A_r1/A_r2)| of p50 per cell; ratios beyond max(S, log 1.10) are marked *."""
import glob, math, os, re, statistics, sys
raw, fam = sys.argv[1], sys.argv[2]
arms = (sys.argv[3] if len(sys.argv) > 3 else "A,B,L").split(",")
data = {}
for a in arms:
    for f in sorted(glob.glob(os.path.join(raw, f"{fam}.{a}.r*.txt"))):
        for l in open(f):
            if not l.startswith("DF107READ\t"): continue
            p = l.rstrip("\n").split("\t"); cls, ps = p[1], p[2]
            kv = dict(x.split("=", 1) for x in p[3:] if "=" in x)
            if kv.get("n", "0") == "0" or "p99_us" not in kv: continue
            data.setdefault((cls, ps), {}).setdefault(a, []).append(kv)
def med(rows, k): return statistics.median(float(r[k]) for r in rows)
print(f"{fam}\tclass\tpass\t" + "\t".join(f"{a}_p50ms" for a in arms) + "\t" + "\t".join(f"{a}/A" for a in arms[1:]) + "\tS\t" + "\t".join(f"{a}_p99/A" for a in arms[1:]) + "\t" + "\t".join(f"{a}_cpu/A" for a in arms[1:]) + "\t" + "\t".join(f"{a}_hwm/A" for a in arms[1:]))
for (cls, ps), d in sorted(data.items()):
    if "A" not in d: continue
    A = d["A"]; a50 = med(A, "p50_us")
    S = abs(math.log(float(A[0]["p50_us"]) / float(A[1]["p50_us"]))) if len(A) > 1 and float(A[1]["p50_us"]) > 0 and float(A[0]["p50_us"]) > 0 else 0
    cells, r99, rc, rh = [], [], [], []
    for a in arms[1:]:
        if a not in d: cells.append("-"); r99.append("-"); rc.append("-"); rh.append("-"); continue
        r = med(d[a], "p50_us") / a50 if a50 else float("nan")
        mark = "*" if a50 and abs(math.log(r)) > max(S, math.log(1.10)) else ""
        cells.append(f"{r:.3f}{mark}")
        r99.append(f"{med(d[a], 'p99_us') / max(med(A, 'p99_us'), 1):.3f}")
        rc.append(f"{med(d[a], 'cpu_us') / max(med(A, 'cpu_us'), 1):.3f}")
        rh.append(f"{med(d[a], 'hwm_kib') / max(med(A, 'hwm_kib'), 1):.3f}")
    print(f"{fam}\t{cls}\t{ps}\t" + "\t".join(f"{med(d[a], 'p50_us')/1000:.2f}" if a in d else "-" for a in arms) + "\t" + "\t".join(cells) + f"\t{S:.2f}\t" + "\t".join(r99) + "\t" + "\t".join(rc) + "\t" + "\t".join(rh))
