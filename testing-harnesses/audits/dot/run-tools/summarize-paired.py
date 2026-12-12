#!/usr/bin/env python3
"""Summarize native rotated-arm receipts without silently dropping incomplete pairs."""
from argparse import ArgumentParser
from collections import defaultdict
from pathlib import Path
from statistics import median
import json

p = ArgumentParser(description=__doc__)
p.add_argument("receipt", type=Path)
p.add_argument("--group", default="lane", help="comma-separated lane fields")
p.add_argument("--metrics", default="cpu,alloc", help="comma-separated numeric fields")
p.add_argument("--invariant", default="", help="fields which must be exact across each lane")
p.add_argument("--stocks", default="0,2", help="two control labels")
p.add_argument("--candidate", default="1", help="treatment label")
args = p.parse_args()
group_fields, fields = args.group.split(","), args.metrics.split(",")
check = tuple(k for k in args.invariant.split(",") if k)
stocks = args.stocks.split(",")
assert len(stocks) == 2
modes = [*stocks, args.candidate]
assert len(set(modes)) == 3
lane_rows = defaultdict(lambda: defaultdict(dict))
for line in args.receipt.read_text().splitlines():
    if " row " not in line:
        continue
    v = dict(x.split("=", 1) for x in line.split(" row ", 1)[-1].split())
    l = tuple(v[k] for k in group_fields)
    rep, mode = int(v["rep"]), v["mode"]
    if mode not in modes:
        continue
    if mode in lane_rows[l][rep]:
        raise SystemExit(f"duplicate row {l} {rep} {mode}")
    lane_rows[l][rep][mode] = v
if not lane_rows:
    raise SystemExit("receipt has no matching rows")
def subratio(a, b):
    return round(median(x / y for x, y in zip(a, b)), 5) if all(b) else None
out = []
for l, r in sorted(lane_rows.items()):
    if any(set(arms) != set(modes) for arms in r.values()):
        raise SystemExit(f"incomplete or extra arms in {l}")
    if sorted(r) != list(range(len(r))):
        raise SystemExit(f"missing repetition in {l}")
    if len({tuple(v[k] for k in check) for arms in r.values() for v in arms.values()}) != 1:
        raise SystemExit(f"not exact across lane {l}")
    result = dict(zip(group_fields, l))
    result["replicates"] = len(r)
    result["metrics"] = {}
    for f in fields:
        a, b, c = [[int(arms[m][f]) for _, arms in sorted(r.items())] for m in modes]
        result["metrics"][f] = {
            "median_stock1_stock2_candidate": [median(a), median(b), median(c)],
            "paired_candidate_over_stock1_stock2": [subratio(c, a), subratio(c, b)],
            "paired_stock1_over_stock2": subratio(a, b),
            "candidate_wins_vs_stock1_stock2": [sum(x < y for x, y in zip(c, a)), sum(x < y for x, y in zip(c, b))],
        }
    out.append(result)
print(json.dumps(out, indent=2))
