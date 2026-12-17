#!/usr/bin/env python3
"""ab.py RUNS_DIR FAMILY...: per family, base vs new placement runs (ABBA): pass CPU, mark (scan) and classify
time, allocation, packs written/bytes written, byte-hours; ratio new/base of means and each arm's A/A spread."""
import sys, json, glob, os
def load(f):
    r = dict(cpu=0, scan=0, cls=0, alloc=0, W=0, C=0, mis=0, placed=0, passes=0, delta=0)
    for l in open(f):
        if l.startswith("F40PASS"):
            p = l.rstrip("\n").split("\t"); j = json.loads(p[2])
            d = dict(kv.split("=", 1) for kv in p[3:] if "=" in kv)
            r["passes"] += 1; r["cpu"] += int(d["cpu_ms"]) / 1000; r["scan"] += int(d["scan_ms"]) / 1000
            r["cls"] += int(d["classify_us"]) / 1e6; r["alloc"] += int(d["alloc"]) / 1e9
            r["W"] += j["W"]; r["C"] += j["C"] / 1e6; r["mis"] += int(d["misplaced"]); r["placed"] += int(d["placed"])
            r["delta"] += d["mark"].strip('"') == "delta"
        elif l.startswith("F40CHECK"):
            d = dict(kv.split("=", 1) for kv in l.split("\t")[1:] if "=" in kv)
            r["bh"] = float(d["byte_hours"]) / 3.6e12; r["wr"] = int(d["write_bytes"]) / 1e6
    return r
keys = ["cpu", "scan", "cls", "alloc", "W", "C", "placed", "bh", "wr"]
print("family\tmetric\tbase(mean)\tnew(mean)\tnew/base\tbase_AA%\tnew_AA%")
for fam in sys.argv[2:]:
    arms = {a: [load(f) for f in sorted(glob.glob(os.path.join(sys.argv[1], f"{fam}-{a}-*.txt")))] for a in ("base", "new")}
    if not arms["base"] or not arms["new"]:
        continue
    for k in keys:
        m = {a: sum(x[k] for x in v) / len(v) for a, v in arms.items()}
        aa = {a: (max(x[k] for x in v) - min(x[k] for x in v)) / max(1e-9, m[a]) * 100 for a, v in arms.items()}
        print(f"{fam}\t{k}\t{m['base']:.3f}\t{m['new']:.3f}\t{m['new']/max(1e-9,m['base']):.3f}\t{aa['base']:.1f}\t{aa['new']:.1f}")
    print(f"{fam}\tdelta_marks\t{arms['base'][0]['delta']}\t{arms['new'][0]['delta']}\tof {arms['new'][0]['passes']}")
