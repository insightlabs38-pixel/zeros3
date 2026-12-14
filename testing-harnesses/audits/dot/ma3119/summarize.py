#!/usr/bin/env python3
from collections import defaultdict
import json
import re
import statistics
import sys

groups=defaultdict(dict)
for line in open(sys.argv[1]):
    if "MA3119_PAIR" not in line:
        continue
    row={key:int(value) for key,value in re.findall(r"([a-z]+)=([0-9]+)",line)}
    groups[row["case"],row["rep"]][row["arm"]]=row
assert len(groups)==30 and all(set(v)=={0,3,4,7} for v in groups.values())
out={}
for case in range(6):
    rows=[groups[case,r] for r in range(5)]
    out[case]={
        "selected":rows[0][0]["selected"],
        "stock_bytes":int(statistics.median(r[0]["bytes"] for r in rows)),
        "combined_bytes":int(statistics.median(r[7]["bytes"] for r in rows)),
        "ordered_arm_bytes":int(statistics.median(r[3]["bytes"] for r in rows)),
        "ratios":{m:{"combined":statistics.median(r[7][m]/r[0][m] for r in rows),
                      "placebo":statistics.median(r[4][m]/r[0][m] for r in rows)}
                  for m in ("bytes","ns","allocs")}}
print(json.dumps(out,indent=2))
