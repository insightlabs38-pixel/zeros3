"""table.py FILE...: medians of run.sh's JSON lines per case and arm."""
import json, statistics as st, sys
rows = {}
for f in sys.argv[1:]:
    for l in open(f):
        if l.startswith('{"Case"'):
            r = json.loads(l)
            rows.setdefault((f.split("/")[-1].removesuffix(".jsonl"), r["Case"], r["Arm"]), []).append(r)
print("| run | case | arm | wall ms (range) | server CPU ms | client CPU ms | on the wire MB | written MB | n |\n|---|---|---|---|---|---|---|---|---|")
for (f, c, a), rs in sorted(rows.items()):
    m = lambda k: st.median(r[k] for r in rs)
    w = [1e3 * r["Wall"] for r in rs]
    print(f"| {f} | {c} | {a} | {st.median(w):.0f} ({min(w):.0f}-{max(w):.0f}) | {1e3*m('ServerCPU'):.0f} | {1e3*m('ClientCPU'):.0f} | {m('WireMB'):.2f} | {m('StoreMB'):.2f} | {len(rs)} |")
