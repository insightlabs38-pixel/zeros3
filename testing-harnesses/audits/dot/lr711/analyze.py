#!/usr/bin/env python3
from pathlib import Path
from collections import defaultdict
import sys

groups = defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
    if "LR711 row " not in line:
        continue
    item = dict(f.split("=", 1) for f in line.split("LR711 row ", 1)[1].split())
    key = tuple(item[x] for x in ("source", "native", "suppressed", "mbit", "warm"))
    rep = int(item["rep"])
    assert rep not in groups[key]
    item["unclassified"] = int(item["gets"]) - int(item["demand"]) - int(item["background"])
    assert item["unclassified"] >= 0
    groups[key][rep] = item

assert len(groups) == 32, f"expected complete 32-cell matrix, {len(groups)} observed"
fields = ("gets", "bytes", "demand", "background", "unclassified", "invalidated", "evictions",
          "retries", "pending_at_end", "repeat_to_whole", "already_decoded", "served_spans", "p95")
for k, r in sorted(groups.items()):
    assert set(r) == {0, 1}
    assert all(int(arm["requests"]) == 48 for arm in r.values())
    metrics = [(m, tuple(int(r[i][m]) for i in range(2))) for m in fields]
    print(*k, *(f"{name}={v[0]}/{v[1]}" for name, v in metrics))
