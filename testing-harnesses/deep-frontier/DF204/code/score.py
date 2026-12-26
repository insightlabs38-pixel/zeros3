#!/usr/bin/env python3
"""score.py FILE: medians over rounds of the sum of the three transitions of each application."""
import json, statistics as st, sys
from collections import defaultdict
sums, watch, commits, settled = defaultdict(lambda: defaultdict(float)), defaultdict(lambda: [0, 0, 0]), defaultdict(list), defaultdict(list)
for l in open(sys.argv[1]):
    who, r, kind, rest = l.split(" ", 3)
    if kind == "COMMIT":
        if r != "watch":
            commits[rest.split()[0]].append(int(rest.split()[1]))
        continue
    if kind != "LAB":
        print("!!", l.strip())
        continue
    d = json.loads(rest)
    if d["app"] == "settled":
        if r != "watch":
            settled[who].append(d["allocated"])
    elif r == "watch":
        w = watch[who, d["app"]]
        w[0] += d["looks"]; w[1] += d["mixed"]; w[2] += d["mixed"] > 0
    else:
        for k in ("wall_us", "cpu_us", "written"):
            sums[who, d["app"], k][r] += d[k]
base = {}
for (who, app, k), v in sorted(sums.items(), key=lambda x: (x[0][1], x[0][2])):
    m = st.median(v.values())
    print(f"{app:6} {k:8} {who:20} {m/1e3 if k!='written' else m/1e6:10.2f} {'ms' if k!='written' else 'MB'}   rounds {[round(x/1e3 if k!='written' else x/1e6,1) for x in v.values()]}")
for w, v in watch.items(): print("observer", w, "looks %d, mixed %d, transitions of 3 with a mixed look %d" % tuple(v))
for w, v in commits.items(): print("transaction", w, "median %.2f ms, max %.2f ms, n %d" % (st.median(v)/1e3, max(v)/1e3, len(v)))
for w, v in settled.items(): print("settled", w, "%.2f MB" % (st.median(v)/1e6))
