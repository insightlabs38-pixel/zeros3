#!/usr/bin/env python3
"""Summarize exact contention intervals, keeping A/A counterfactuals."""
import json
from pathlib import Path
import re
import statistics
import sys

s=Path(sys.argv[1]).read_text()
assert "MA3128 exact signed archived lookups=4608 ordinary writes=1008" in s
d={}
for row in s.splitlines():
    if "MA3128_PAIR " not in row:
        continue
    x={k:int(v) for k,v in re.findall(r"(\w+)=(\d+)",row.split("MA3128_PAIR ",1)[1])}
    k=(x["cache"],x["width"],x["rep"],x["arm"])
    assert k not in d
    d[k]=x
assert len(d)==48
out={}
for c,w in sorted({(a,b) for a,b,_,_ in d}):
    cell={}
    for metric in ("read_p95","write_p95"):
        values=[[d[c,w,r,a][metric] for r in range(4)] for a in range(3)]
        normalized=[statistics.median(c1/b for b,c1 in zip(values[0],v)) for v in values]
        cell[metric]=dict(
            normal=statistics.median(values[0]),
            pinned=statistics.median(values[1]),
            identical_control=statistics.median(values[2]),
            pinned_paired_relative=round(normalized[1],4),
            identical_paired_relative=round(normalized[2],4),
            pinned_paired_wins=sum(b>a for b,a in zip(values[0],values[1])),
            identical_paired_wins=sum(b>a for b,a in zip(values[0],values[2])))
    out[f"cache{c}-history{w}"]=cell
print(json.dumps(out,indent=2))
