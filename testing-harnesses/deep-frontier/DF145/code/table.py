"""table.py out.jsonl...: medians over rounds of every measurement, pin / pin2 (A/A) / new."""
import json, sys, statistics as st, collections
g = collections.defaultdict(lambda: collections.defaultdict(list))
keys = ["us", "cpu_us", "p50_us", "p99_us", "read", "written", "alloc", "stored", "overhead"]
for p in sys.argv[1:]:
    for l in open(p):
        d = json.loads(l)
        name = d["m"] + "".join(f" {k}={d[k]}" for k in ("mib", "bytes", "i") if k in d)
        for k in keys:
            if k in d: g[(name, k)][d["who"]].append(d[k])
def f(v): return f"{v:,.0f}" if abs(v) >= 100 else f"{v:.1f}"
print("| measurement | value | pin | pin again | new | new/pin |\n|---|---|---|---|---|---|")
for (n, k), w in g.items():
    a, b, c = (st.median(w[x]) if w[x] else float("nan") for x in ("pin", "pin2", "new"))
    print(f"| {n} | {k} | {f(a)} | {f(b)} | {f(c)} | {c/a if a else float('nan'):.3f} |")
