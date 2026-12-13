#!/usr/bin/env python3
"""Validate native verifier/carry bench identities before comparing timings."""
from argparse import ArgumentParser
from collections import defaultdict
import json
from pathlib import Path
import re
from statistics import median

p=ArgumentParser(description=__doc__)
p.add_argument("study",choices=("2822","2824","2825"))
p.add_argument("logs",nargs="+",type=Path)
a=p.parse_args()
cells=defaultdict(dict)
for file in a.logs:
    for line in file.read_text().splitlines():
        marker=" MA"+a.study+" "
        if marker not in line:
            continue
        d=dict(re.findall(r"(\w+)=([\w-]+)",line.split(marker,1)[1]))
        cell=d.get("shape","applied")
        if "version" in d: cell=d["version"]+"/"+cell
        k=d["arm"],int(d["pair"])
        assert k not in cells[cell], (cell,k)
        cells[cell][k]=d
if a.study=="2824":
    expected={"archive","replicated-widths","spare-cap","applied"}
    arms=("trim","views")
else:
    lanes={"raw-small","wide-last","compressed-small","raw-dense" if a.study=="2822" else "raw-page"}
    expected={v+"/"+s for v in ("1","2") for s in lanes}
    arms=("peek",) if a.study=="2822" else ("narrow","peek")
assert set(cells)==expected,(set(cells),expected)
out={}
for cell,rows in sorted(cells.items()):
    assert set(rows)=={(arm,i) for arm in ("stock",*arms) for i in range(6)},(cell,set(rows))
    exact={}
    for field in ("rows","records","reps","scans","encoded","batches","tail","packs","id","signed","bytes"):
        if field not in rows["stock",0]:continue
        found={r[field] for r in rows.values()}
        assert len(found)==1,(field,cell,found)
        exact[field]=found.pop()
    if cell=="applied":
        assert int(exact["signed"])==8 and int(exact["packs"])>2 and int(exact["rows"])>=16000
    if cell.endswith("compressed-small"):
        assert int(exact["encoded"])>0
    ms={}
    for arm in arms:
        m={}
        for cost in ("alloc","slots","cpu","wall"):
            if cost not in rows["stock",0]:continue
            x,y=([int(rows[b,i][cost]) for i in range(6)] for b in ("stock",arm))
            assert min(x)>0 and min(y)>0,(cell,cost,x,y)
            m[cost]=dict(owner=x,candidate=y,ratio=median(v/u for u,v in zip(x,y)),
                         wins=sum(v<u for u,v in zip(x,y)))
        ms[arm]=m
    out[cell]=dict(exact=exact,metrics=ms)
print(json.dumps(out,indent=2))
