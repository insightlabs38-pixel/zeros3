#!/usr/bin/env python3
"""median (min-max) per case and arm of run.py's output"""
import json, sys, statistics as st
rows = [json.loads(l) for l in open(sys.argv[1])]
seen = []
for r in rows:
    if r["case"] != "online" and (r["case"], r["arm"]) not in seen: seen.append((r["case"], r["arm"]))
f = lambda v: "%.2f (%.2f-%.2f)" % (st.median(v), min(v), max(v))
print("| case | arm | wall s | CPU s | RSS MB | written MB | left beside the result MB |\n|---|---|---|---|---|---|---|")
for c, a in sorted(seen, key=lambda x: (["py", "node", "big", "vol"].index(x[0]), x[1])):
    x = [r for r in rows if (r["case"], r["arm"]) == (c, a)]
    m = lambda k: "%d" % st.median(r[k] for r in x)
    print("|", " | ".join([c, a, f([r["wall"] for r in x]), f([r["cpu"] for r in x]), m("rss_mb"), m("wrote_mb"), m("staging_mb")]), "|")
o = [r for r in rows if r["case"] == "online"]
if o:
    k = [x for x in o[0] if x not in ("case",)]
    print("\n| " + " | ".join(k) + " |\n|" + "---|" * len(k))
    for r in o: print("| " + " | ".join(str(r[x]) for x in k) + " |")
