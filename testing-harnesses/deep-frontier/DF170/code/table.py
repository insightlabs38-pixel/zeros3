# table.py OUT.jsonl...: medians over rounds of each phase's sum over its steps; ratios to the pin, A/A beside.
import json, statistics as st, sys
R = {}
bad = 0
for f in sys.argv[1:]:
    for l in open(f):
        if not l.startswith("{"):
            bad += 1; print("!", l.strip()); continue
        r = json.loads(l)
        c = R.setdefault((r["in"], r["m"]), {}).setdefault(r["who"], {}).setdefault(r["round"], {})
        for k in ("cpu", "ms", "rd_kb", "alloc_kb", "kb", "graph_kb"):
            if k in r: c[k] = c.get(k, 0) + r[k]
print("| input, phase | CPU ms pin / new | ratio (A/A) | wall ms | read MB | allocated MB |\n|---|---|---|---|---|---|")
for (i, m), w in R.items():
    g = lambda who, k: st.median(v.get(k, 0) for v in w[who].values())
    if m == "heap":
        print(f"| {i}, resident heap MB | {g('pin','kb')/1e3:.1f} / {g('new','kb')/1e3:.1f} | {g('new','kb')/g('pin','kb'):.2f} ({g('pin2','kb')/g('pin','kb'):.2f}) | | | |"); continue
    p = g("pin", "cpu") or 1
    print(f"| {i}, {m} | {p:.1f} / {g('new','cpu'):.1f} | {g('new','cpu')/p:.2f} ({g('pin2','cpu')/p:.2f}) | {g('pin','ms'):.1f} / {g('new','ms'):.1f} | "
          f"{g('pin','rd_kb')/1e3:.1f} / {g('new','rd_kb')/1e3:.1f} | {g('pin','alloc_kb')/1e3:.1f} / {g('new','alloc_kb')/1e3:.1f} |")
