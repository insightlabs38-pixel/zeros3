#!/usr/bin/env python3
"""summarize.py FILE...: medians per (prefix, regime, lane, variant) over reps of
DF80 lane lines (lane.sh JSON), one row each: wall s, CPU s, max RSS, GETs,
GET MB, proxy span ms, foreground p50/p95/p99 ms. Ratio column: variant over
the 'base' row of the same group (A/A: 'aa' over 'cand')."""
import json, sys, statistics as st, collections

rows = collections.defaultdict(list)
for fn in sys.argv[1:]:
    for line in open(fn):
        try:
            d = json.loads(line)
        except ValueError:
            continue
        pfx, rtt, bw, lane, var, rep = d["tag"].split("-")
        rows[(pfx, f"{rtt}/{bw}", lane, var)].append(d)

def med(ds, k):
    v = [float(d[k]) for d in ds if d.get(k) not in (None, "")]
    return st.median(v) if v else None

keys = [("wall_s", "wall"), ("user_s", "user"), ("maxrss_kb", "rss"), ("gets", "gets"),
        ("get_bytes", "getB"), ("span_ms", "span"), ("p50", "p50"), ("p95", "p95"), ("p99", "p99"),
        ("hwm_kb", "hwm")]
groups = collections.defaultdict(dict)
for (pfx, rg, lane, var), ds in rows.items():
    groups[(pfx, rg, lane)][var] = {short: med(ds, k) for k, short in keys} | {"n": len(ds)}
print("prefix regime lane variant n " + " ".join(s for _, s in keys) + "  primary/ref")
for g in sorted(groups):
    vs = groups[g]
    for var in sorted(vs, key=lambda v: {"base": 0, "cand": 1, "aa": 2}.get(v, 3)):
        m = vs[var]
        prim = "wall" if m["wall"] is not None else ("p95" if m["p95"] is not None else "span")
        ref = vs.get("cand" if var == "aa" else "base")
        ratio = ""
        if var != "base" and ref and ref.get(prim) and m.get(prim) is not None:
            ratio = f"{prim} {m[prim] / ref[prim]:.3f}"
        cells = " ".join("-" if m[s] is None else f"{m[s]:.4g}" for _, s in keys)
        print(f"{g[0]} {g[1]} {g[2]} {var} {m['n']} {cells}  {ratio}")
