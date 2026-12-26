#!/usr/bin/env python3
"""table.py FILE.jsonl: medians per query and arm."""
import collections, json, statistics as st, sys
g = collections.defaultdict(list)
for l in open(sys.argv[1]):
    r = json.loads(l)
    if "arm" in r:
        g[r["table"], r["query"], r["arm"]].append(r)
    else:
        print(l.strip())
for k in g:
    m = lambda f: st.median(r.get(f, 0) for r in g[k])
    print("%-10s %-22s %-7s wall %7.3f (open %6.3f) cpu %6.2f read %8.1f sent %8.2f MB rows %d groups %d/%d" % (*k, m("wall_s"), m("open_s"), m("cpu_s"), m("read_mb"), m("sent_mb"), m("rows"), m("row_groups_kept"), m("row_groups")))
