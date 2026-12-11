#!/usr/bin/env python3
# summarize.py ab-output.txt: per lane, median B/A of ns/op and cpu-ns/op over rounds (and min/max).
import re, sys, statistics as st
from collections import defaultdict
v = defaultdict(lambda: defaultdict(lambda: defaultdict(list)))
for line in open(sys.argv[1]):
    m = re.match(r'(A|B) r(\d+) (\S+)\s+\d+\s+(\d+) ns/op.*', line)
    if not m:
        continue
    side, r, lane, ns = m.group(1), int(m.group(2)), re.sub(r'-\d+$', '', m.group(3)), float(m.group(4))
    c = re.search(r'(\d+) cpu-ns/op', line)
    v[lane][r][side] = (ns, float(c.group(1)) if c else None)
for lane, rs in v.items():
    w, c = [], []
    for r, d in rs.items():
        if 'A' in d and 'B' in d:
            w.append(d['B'][0] / d['A'][0])
            if d['A'][1] and d['B'][1]:
                c.append(d['B'][1] / d['A'][1])
    if w:
        print(f"{lane:70s} wall {st.median(w):.2f} [{min(w):.2f}-{max(w):.2f}]  cpu {st.median(c) if c else float('nan'):.2f} [{min(c) if c else 0:.2f}-{max(c) if c else 0:.2f}]  n={len(w)}")
