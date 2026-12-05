#!/usr/bin/env python3
"""F20 value per byte by plan-cache kind. CPU value of kind X = optimize CPU of the lane without X (static-noX) minus
the static lane's; bytes of X = its resident bytes in the static lane's cache, averaged over passes (tracked from
the event log: puts add, evictions remove) and at the peak pass. Writes kindvalue.tsv in the lanes directory.
usage: python3 -I kindvalue.py LANES_DIR"""
import json, os, sys, collections
D = sys.argv[1]

def cpu(l):
    p = os.path.join(D, f"lane-{l}.jsonl")
    if not os.path.exists(p):
        return None
    return sum(json.loads(x).get("cpu_s", 0) for x in open(p) if '"optimize"' in x)

res, kind_of, per_pass = {}, {}, []
for line in open(os.path.join(D, "pclog-static.txt")):
    f = line.split()
    if f[0] == "put":
        res[f[2]] = (f[1], int(f[4])); kind_of[f[2]] = f[1]
    elif f[0] in ("evict", "purge"):
        res.pop(f[2], None)
    elif f[0] == "end":
        c = collections.Counter()
        for k, (kind, n) in res.items():
            c[kind] += n
        per_pass.append(c)
base = cpu("static")
with open(os.path.join(D, "kindvalue.tsv"), "w") as out:
    out.write("kind\tcpu_without_s\tcpu_value_s\tavg_resident_bytes\tpeak_resident_bytes\tcpu_s_per_MiB_avg\n")
    for k in "FDEPLSRN":
        c = cpu(f"static-no{k}")
        avg = sum(p[k] for p in per_pass) / max(1, len(per_pass))
        peak = max((p[k] for p in per_pass), default=0)
        v = None if c is None else c - base
        per = "" if v is None or avg == 0 else f"{v / (avg / 2**20):.2f}"
        out.write(f"{k}\t{'' if c is None else f'{c:.1f}'}\t{'' if v is None else f'{v:.1f}'}\t{avg:.0f}\t{peak}\t{per}\n")
print(open(os.path.join(D, "kindvalue.tsv")).read())
