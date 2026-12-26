"""Medians of the rounds in a file of lab.py's, summed over the generations. table.py FILE"""
import collections, json, statistics as st, sys
d = collections.defaultdict(lambda: collections.defaultdict(list))
for l in open(sys.argv[1]):
    r = json.loads(l)
    for k, v in r.items():
        if isinstance(v, (int, float)) and k != "gen":
            d[r["set"], r["arm"], r["gen"]][k].append(v)
    if "failed" in r:
        d[r["set"], r["arm"], r["gen"]]["failed"].append(1)
for s in sorted({k[0] for k in d}):
    print("set", s)
    for arm in ("export", "table", "exact", "prefix", "spark", "again", "clone"):
        g = [d[k] for k in sorted(d) if k[:2] == (s, arm)]
        m = lambda k: [round(st.median(x[k]), 3) if x[k] else None for x in g]
        print(f"  {arm:7}", "wall", m("wall"), "sum", round(sum(m("wall")), 2), "| cpu", m("cpu"), "sum", round(sum(m("cpu")), 2), "| store MB", [v and round(v / 1e6, 1) for v in m("store_grew")],
              "| file MB", [v and round(v / 1e6, 2) for v in m("file")], "| equal", [len(x["equal"]) for x in g], "failed", [len(x["failed"]) for x in g])
    t = [d[k] for k in sorted(d) if k[:2] == (s, "table")]
    m = lambda k: [st.median(x[k]) for x in t]
    print("  carried / new", [round(a / (b + c), 4) for a, b, c in zip(m("carried"), m("new_data"), m("new_metadata"))], "rewritten", m("rewritten"), "new metadata", m("new_metadata"),
          "ratio", round(sum(m("rewritten")) / sum(m("new_metadata")), 2))
