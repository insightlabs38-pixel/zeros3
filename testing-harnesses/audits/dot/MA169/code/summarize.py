#!/usr/bin/env python3
"""Independent median of repetition metrics (times in ms, file size bytes)."""
from collections import defaultdict
from statistics import median
import sys

for path in sys.argv[1:]:
    print(path)
    lanes = defaultdict(list)
    for row in open(path):
        s = row.split()
        if not s:
            continue
        if s[0] == "MA169BATCH":
            (_, kind, workers, rep, mode, n, elapsed, p50, p95, calls,
             sync_ns, marks, mark_ns, file_bytes) = s
            lanes[(kind, workers, mode)].append(
                tuple(map(int, [elapsed, p95, calls, file_bytes, sync_ns])))
        elif s[0] == "MA169CLASS":
            _, rep, mode, lane, p50, p95 = s
            lanes[("mixed-parts" if lane == "0" else "mixed-roots",
                   "32", mode)].append(tuple(map(int, [p50, p95])))
    for key, values in sorted(lanes.items()):
        divisor = [1e6, 1e6, 1, 1, 1e6]
        print(*key, *(round(median(col)/divisor[i], 4)
                      for i, col in enumerate(zip(*values))), "n=", len(values))
