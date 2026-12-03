#!/usr/bin/env python3
"""Summarize DF29 delta-frame lanes: cold allocation (cold.sh) and optimize CPU (lanes jsonl), control
d25-* (DEFLATE frames) against def-* (LZRC frames). Usage: summarize.py cold.txt lanes.jsonl [...]"""
import json, re, sys
cold, cpu = {}, {}
for path in sys.argv[1:]:
    for line in open(path):
        m = re.match(r"(\S+)/(\S+) cold_alloc=(\d+) bodies=\d+ verify=(\w+)", line)
        if m:
            cold[m[1], m[2]] = (int(m[3]), m[4])
        elif line.startswith("{"):
            r = json.loads(line)
            if r.get("kind") == "lane" and "migrate_cpu_s" in r:
                cpu[r["family"], r["lane"]] = (r["migrate_cpu_s"], r["verify_ok"])
fams = sorted({f for f, _ in cold})
tot = {}
print(f"{'family':12} {'prof':8} {'cdc':>10} {'DEFLATE fr':>11} {'LZRC fr':>11} {'delta':>8} {'cpu ctl':>8} {'cpu new':>8} ratio verify")
for f in fams:
    for prof in ("mixed", "archive"):
        a, b = cold.get((f, "d25-" + prof)), cold.get((f, "def-" + prof))
        if not a or not b:
            continue
        ca, cb = cpu.get((f, "d25-" + prof), (0, True)), cpu.get((f, "def-" + prof), (0, True))
        ok = a[1] == b[1] == "ok" and ca[1] and cb[1]
        print(f"{f:12} {prof:8} {cold[f, 'cdc'][0]:10} {a[0]:11} {b[0]:11} {100*(b[0]-a[0])/a[0]:+7.2f}% {ca[0]:8.2f} {cb[0]:8.2f} {cb[0]/max(ca[0],1e-9):5.2f} {'ok' if ok else 'FAIL'}")
        if a[0] < cold[f, "cdc"][0]:
            t = tot.setdefault(prof, [0, 0])
            t[0] += a[0]; t[1] += b[0]
for prof, (a, b) in tot.items():
    print(f"families with deltas, {prof}: {a} -> {b} ({100*(b-a)/a:+.2f}%)")
