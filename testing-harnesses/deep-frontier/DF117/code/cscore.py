#!/usr/bin/env python3
"""cscore.py RUNS FAMILY...: migration-policy arms (code/cqueue.sh): byte-hours (local allocation, GB-h), device
writes (MB), pass CPU (s), placement rewrites, misplaced debt (logical misplaced bytes seen by each pass x the
84 h until the next one, GB-h; incomplete for the no-placement arm, which places nothing) and the final census
(packs / small packs / bytes / live bytes per tier)."""
import sys, json, os
print("family\tarm\tbyte_hours_GBh\twrites_MB\tpass_cpu_s\tplaced\tpacks_written\tmisplaced_debt_GBh\tcensus")
for fam in sys.argv[2:]:
    for arm in ("inc", "q0", "q25", "q50", "d0", "d25", "d50", "d75", "off"):
        f = os.path.join(sys.argv[1], f"c-{fam}-{arm}.txt")
        if not os.path.exists(f): continue
        cpu = placed = W = debt = 0; bh = wr = 0; census = ""
        for l in open(f):
            p = l.rstrip("\n").split("\t")
            if l.startswith("F40PASS"):
                d = dict(kv.split("=", 1) for kv in p[3:] if "=" in kv); j = json.loads(p[2])
                cpu += int(d["cpu_ms"]) / 1000; placed += int(d["placed"]); W += j["W"]
                debt += int(d.get("mis_bytes", 0)) * 84 / 1e9
            elif l.startswith("F40CHECK"):
                d = dict(kv.split("=", 1) for kv in p[1:] if "=" in kv)
                bh = float(d["byte_hours"]) / 1e9; wr = int(d["write_bytes"]) / 1e6
            elif len(p) > 2 and p[2] == "census":
                census = " ".join(x for x in p if x.startswith(("hot=", "warm=", "cold=")))
        print(f"{fam}\t{arm}\t{bh:.0f}\t{wr:.1f}\t{cpu:.1f}\t{placed}\t{W}\t{debt:.1f}\t{census}")
