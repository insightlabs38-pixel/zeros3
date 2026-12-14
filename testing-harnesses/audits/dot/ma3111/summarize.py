#!/usr/bin/env python3
"""Summarize complete, exact history-page shadow receipts only."""
import argparse
from collections import defaultdict
import json
from pathlib import Path
import re

p = argparse.ArgumentParser()
p.add_argument("receipt",type=Path)
a = p.parse_args()
text=a.receipt.read_text()
assert "MA3111 exact release archive page layouts=15 checked point decodes=1920" in text
assert "--- PASS: TestMA3111ReleaseHistoryPages" in text
lanes=defaultdict(dict)
for line in text.splitlines():
    if "MA3111_LANE " not in line:
        continue
    row=dict(re.findall(r"(\w+)=([\w-]+)",line.split("MA3111_LANE ",1)[1]))
    lane=row.pop("lane")
    row={k:int(v) for k,v in row.items()}
    key=row.pop("group"),row.pop("level")
    assert key not in lanes[lane]
    lanes[lane][key]=row
assert set(lanes)=={"curl-changed","curl-forced","cmake-holdout"}
out={}
dims=("container","extents","pointwire","pointexpanded")
for name,arms in lanes.items():
    assert set(arms)=={(1,0),(1,1),(1,6),(4,1),(8,1)}
    base=arms[1,0]
    report=[]
    for (group,level),x in sorted(arms.items()):
        assert all(x[k]==base[k] for k in ("objects","archives","pages","nsbytes","rawpage"))
        dominated=any(
            (g,l)!=(group,level)
            and all(y[k]<=x[k] for k in dims)
            and any(y[k]<x[k] for k in dims)
            for (g,l),y in arms.items())
        report.append(dict(group=group,level=level,
                           shadow_logical_saved=base["container"]-x["container"],
                           shadow_extents_saved=base["extents"]-x["extents"],
                           point_wire_relative=round(x["pointwire"]/base["pointwire"],4),
                           point_expand_relative=round(x["pointexpanded"]/base["pointexpanded"],4),
                           weakly_dominated=dominated))
    out[name]=dict(namespace_bytes=base["nsbytes"],history_page_bytes=base["rawpage"],history_pages=base["pages"],versions=base["archives"],arms=report)
print(json.dumps(out,indent=2))
