#!/usr/bin/env python3
"""Validate rows/cells and summarize paired pack planner and applied results."""
from argparse import ArgumentParser
from collections import defaultdict
import json
from pathlib import Path
import re
from statistics import median

p=ArgumentParser(description=__doc__)
p.add_argument("study",choices=("2820","2821"))
p.add_argument("logs",nargs="+",type=Path)
a=p.parse_args()
cells=defaultdict(dict)
for file in a.logs:
    for line in file.read_text().splitlines():
        marker=" MA"+a.study+" "
        if marker not in line:
            continue
        d=dict(re.findall(r"(\w+)=([\w-]+)",line.split(marker,1)[1]))
        cell=d["shape"] if "shape" in d else "applied"
        k=d["arm"],int(d["pair"])
        assert k not in cells[cell], (cell,k)
        cells[cell][k]=d
if a.study=="2820":
    assert set(cells)=={"archive","replicated-widths","spare-cap","applied"},set(cells)
else:
    assert set(cells)=={"dense","fragmented","sparse"},set(cells)
out={}
for cell,rows in sorted(cells.items()):
    candidate = "views" if a.study=="2820" else "counts"
    assert set(rows)=={(arm,i) for arm in ("stock",candidate) for i in range(6)},(cell,set(rows))
    exact={}
    for field in ("rows","reps","groups","batches","tail","packs","id","signed","bytes"):
        if field not in rows["stock",0]:continue
        found={r[field] for r in rows.values()}
        assert len(found)==1,(field,cell,found)
        exact[field]=found.pop()
    if cell=="applied":
        assert int(exact["signed"])==8 and int(exact["packs"])>1
    ms={}
    for cost in ("alloc","slots","cpu","wall"):
        if cost not in rows["stock",0]:continue
        x,y=([int(rows[b,i][cost]) for i in range(6)] for b in ("stock",candidate))
        # CPU and wall clocks should both exceed timer granularity.
        assert min(x)>0 and min(y)>0,(cell,cost,x,y)
        ms[cost]=dict(owner=x,candidate=y,ratio=median(v/u for u,v in zip(x,y)),
                       wins=sum(v<u for u,v in zip(x,y)))
    out[cell]=dict(exact=exact,metrics=ms)
print(json.dumps(out,indent=2))
