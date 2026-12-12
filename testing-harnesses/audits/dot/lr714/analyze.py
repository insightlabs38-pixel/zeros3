#!/usr/bin/env python3
"""Pair admission policies per wave and compare cumulative warm horizons."""
import sys
from pathlib import Path
from statistics import median
from collections import defaultdict

items = defaultdict(lambda: defaultdict(lambda: defaultdict(dict)))
for line in Path(sys.argv[1]).read_text().splitlines():
    if "LR714 row " not in line:
        continue
    v = dict(x.split("=", 1) for x in line.split("LR714 row ", 1)[1].split())
    cell = v["source"], v["mbit"], v["kind"]
    rep, seq, held = int(v["rep"]), int(v["seq"]), v["cache"]
    assert int(v["requests"]) == 48 and held not in items[cell][rep][seq]
    items[cell][rep][seq][held] = v

assert len(items) == 12
def describe(c, b):
    if all(b):
        return f"{median(x / y for x, y in zip(c, b)):.3f}"
    return f"{median(b):g}→{median(c):g}"

for cell, rr in sorted(items.items()):
    assert set(rr) == {0, 1}
    for waves in rr.values():
        assert set(waves) == set(range(5))
        assert all(set(row) == {"false", "true"} for row in waves.values())
    print(*cell)
    for seq in range(5):
        parts = []
        for field in ("gets", "bytes", "demand", "cpu", "wall", "p95", "repeat_to_whole", "slice_hits", "slice_cache_bytes", "served_spans"):
            b, c = ([int(rr[r][seq][m][field]) for r in (0, 1)] for m in ("false", "true"))
            parts.append(f"{field}:{describe(c, b)}")
        print(f" wave {seq}:", " ".join(parts))
    for begin, stop in ((0,1),(0,2),(0,4),(0,5),(1,3),(1,5)):
        parts = []
        for field in ("gets", "bytes", "cpu", "wall"):
            b, c = ([sum(int(rr[r][seq][m][field]) for seq in range(begin,stop)) for r in (0, 1)]
                    for m in ("false", "true"))
            parts.append(f"{field}:{describe(c, b)}")
        print(f" waves {begin}..{stop-1}:", " ".join(parts))
