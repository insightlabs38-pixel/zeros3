#!/usr/bin/env python3
# lifesum.py RUN.txt... : one row per DF85-lab run (DF101 lifetime-class arms): byte-hours, device writes,
# maintenance packs/bytes written, dead bytes and packs at the end of the trace and after convergence, CPU.
import json, re, sys
print("run\tbyte_hours\twrite_bytes\tmaint_packs\tmaint_bytes\tpk_dead_end\tpacks_end\tpacks_fin\talloc_fin\tcpu_s\tcheck")
for f in sys.argv[1:]:
    W = C = 0; cpu = 0.0; bh = wb = None; dead = packs = pf = af = None; chk = "?"
    for ln in open(f):
        p = ln.rstrip("\n").split("\t")
        if p[0] == "DF85PASS":
            try: j = json.loads(p[2])
            except ValueError: continue
            W += j["W"]; C += j["C"]
        elif p[0] == "DF85STEP":
            cpu += float(re.search(r"cpu=([\d.]+)", ln).group(1))
            if p[2] == "dissect:fin":
                pf = re.search(r"packs=(\d+)", ln).group(1); af = re.search(r"alloc=(\d+)", ln).group(1)
        elif p[0] == "DF85PHYS" and p[1] == "end":
            dead = re.search(r"pk_dead=(\d+)", ln).group(1); packs = re.search(r"packs=(\d+)", ln).group(1)
        elif p[0] == "DF85CHECK":
            bh = re.search(r"byte_hours=(\d+)", ln).group(1); wb = re.search(r"write_bytes=(\d+)", ln).group(1)
            chk = re.search(r"verify_deep=(\w+)", ln).group(1)
    print(f"{f.rsplit('/',1)[-1][:-4]}\t{bh}\t{wb}\t{W}\t{C}\t{dead}\t{packs}\t{pf}\t{af}\t{cpu:.2f}\t{chk}")
