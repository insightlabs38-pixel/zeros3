#!/usr/bin/env python3
import sys
from collections import defaultdict
from pathlib import Path
from statistics import median

results = defaultdict(lambda: defaultdict(dict))
for line in Path(sys.argv[1]).read_text().splitlines():
    if "LR709 row " not in line:
        continue
    v = dict(x.split("=", 1) for x in line.split("LR709 row ", 1)[1].split())
    key = tuple(v[k] for k in ("source", "mbit", "workers", "kind", "warm"))
    rep, native = int(v["rep"]), v["native"]
    assert native not in results[key][rep] and int(v["requests"]) == 48
    results[key][rep][native] = v

assert len(results) == 16
for key, reps in sorted(results.items()):
    assert set(reps) == {0, 1, 2, 3}
    assert all(set(r) == {"true", "false"} for r in reps.values())
    cells = []
    for name in ("bytes", "gets", "cpu", "p50", "p95", "wall"):
        control = [int(reps[i]["false"][name]) for i in range(4)]
        candidate = [int(reps[i]["true"][name]) for i in range(4)]
        if all(control):
            ratios = [b / a for a, b in zip(control, candidate)]
            cells.append(f"{name}:{median(ratios):.3f}[{min(ratios):.3f},{max(ratios):.3f}]")
        else:
            cells.append(f"{name}: raw median {median(control)}→{median(candidate)}")
    print(*key, *cells)
