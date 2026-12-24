# table.py FILE...: medians per shape, step, network and arm
import json, statistics, sys
rows = {}
for f in sys.argv[1:]:
    for l in open(f):
        d = json.loads(l)
        rows.setdefault((d["net"], d["shape"], d["step"]), {}).setdefault(d["arm"], []).append(d)
arms = sorted({a for r in rows.values() for a in r})
print("| rtt:mbit | shape | step | arm | ms (min..max) | CPU ms | up MB | down MB | requests | remote MB after |\n|---|---|---|---|---|---|---|---|---|---|")
for k, r in rows.items():
    for a in arms:
        if a in r:
            m = lambda f: statistics.median(d[f] for d in r[a])
            t = [d["ms"] for d in r[a]]
            print("|", " | ".join(k), "|", a, f"| {m('ms'):.0f} ({min(t)}..{max(t)}) | {m('cpu_ms'):.0f} | {m('up_mb'):.2f} | {m('down_mb'):.2f} | {m('reqs'):.0f} | {m('mb'):.1f} |")
