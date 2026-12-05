#!/usr/bin/env python3
"""F21 RETENTION_TRACE.tsv: per arrival, the liveness/retirement/reuse events of step 1 with the measured store
bytes of both lanes. extra_bytes = reservoir lane minus base lane from that event until the next (C from the base's
prune until the arrival, measured at the arrival's live set; R1 - A1 after the arrival; 0 once the arrival itself is
pruned). saving = the arrival's own bytes avoided (G_live - G_nat), booked at the arrival.
usage: python3 -I make_trace.py STEP1.jsonl ARRIVALS.tsv OUT.tsv"""
import csv, json, sys
J, A, OUT = sys.argv[1:4]
arr = {(r["package"], r["version"]): r for r in csv.DictReader(open(A), delimiter="\t")}
with open(OUT, "w") as f:
    f.write("package\tarrival\tnatural_base\tevent\tutc\tbase_lane_bytes\treservoir_lane_bytes\textra_bytes\tsaving\n")
    for j in sorted((json.loads(l) for l in open(J)), key=lambda j: (j["package"], arr[(j["package"], j["version"])]["t_arrival"])):
        a = arr[(j["package"], j["version"])]
        B, R = j["base"], j["res"]
        ev = [("base_pruned", a["t_prune"], B["m0"], R["m0"], R["m0"] - B["m0"], 0),
              ("arrival", a["t_arrival"], B["m1"], R["m1"], R["m1"] - B["m1"], (B["m1"] - B["m0"]) - (R["m1"] - R["m0"])),
              ("arrival_pruned" if a["t_arrival_pruned"] else "still_live_2026-12-05", a["t_arrival_pruned"] or "2026-12-05T00:00:00Z", "", "", 0, 0)]
        for e in ev:
            f.write("\t".join(map(str, (j["package"], j["version"], a["base"]) + e)) + "\n")
