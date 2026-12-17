#!/usr/bin/env python3
# agg.py RECEIPTS.jsonl...: medians per (binary, lane, regime, step) of wall,
# requests (both proxies), client CPU, server CPU (A+B), client max RSS, and
# wire bytes (both directions, both proxies). Labels: BIN-LANE-RTT-REP-STEP
# or BIN-LANE-RTT-STEP (BIN-RTT-STEP: crypto tree).
import json, sys, statistics, collections
rows = collections.defaultdict(list)
for path in sys.argv[1:]:
    for line in open(path):
        r = json.loads(line); p = r["label"].split("-")
        if len(p) == 3:  # screen1 (crypto tree): BIN-RTT-STEP
            p = [p[0], "crypto"] + p[1:]
        bin_, lane, rtt, step = p[0], p[1], p[2], p[-1]
        rows[(lane, rtt, step, bin_)].append((
            r["wall_s"], r["pa"]["req"] + r["pb"]["req"], r["user_s"] + r["sys_s"],
            r["srvA_cpu_s"] + r["srvB_cpu_s"], r["maxrss_kb"] / 1024,
            (r["pa"]["up_b"] + r["pa"]["down_b"] + r["pb"]["up_b"] + r["pb"]["down_b"]) / 1e6))
print("lane\trtt_ms\tstep\tbinary\tn\twall_s\trequests\tclient_cpu_s\tserver_cpu_s\tclient_rss_mib\twire_mb")
for k in sorted(rows):
    v = rows[k]; med = [statistics.median(c) for c in zip(*v)]
    print("\t".join(map(str, k)) + f"\t{len(v)}\t{med[0]:.2f}\t{med[1]:.0f}\t{med[2]:.2f}\t{med[3]:.2f}\t{med[4]:.0f}\t{med[5]:.1f}")
