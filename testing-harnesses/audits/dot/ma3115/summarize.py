#!/usr/bin/env python3
"""Verify wire receipts and summarize paired owner/portfolio/control runs."""
import json
from pathlib import Path
import re
import statistics
import sys

p=Path(sys.argv[1])
data, wires = {}, {}
rep=-1
for s in p.read_text().splitlines():
    if s.startswith("MA3115_ROUND"):
        arm=s.rsplit("=",1)[-1]
        rep+=1
    if "MA3115_BATCH " not in s:
        continue
    row=dict(re.findall(r"(\w+)=([\w-]+)",s.split("MA3115_BATCH ",1)[1]))
    k=(row["txn"],row["lane"])
    wire=wires.setdefault(k,row["wire"])
    assert wire==row["wire"],"wire was not identical across release arms"
    data[k,rep//3,arm,int(row["batch"])]=row
assert len(data)==270 and rep==14
out={}
for k,w in sorted(wires.items()):
    metrics={}
    for metric in ("ns","cpu","bytes","allocs","read_p95"):
        if metric=="read_p95" and k[-1]!="mixed-read":
            continue
        rows={}
        for arm in "ABC":
            rows[arm]=[statistics.median(int(data[k,rep,arm,b][metric]) for b in range(3)) for rep in range(5)]
        assert min(rows["A"])>0
        metrics[metric]=dict(
            stock=statistics.median(rows["A"]),
            candidate=statistics.median(rows["B"]),
            placebo=statistics.median(rows["C"]),
            candidate_paired=round(statistics.median(b/a for a,b in zip(rows["A"],rows["B"])),4),
            placebo_paired=round(statistics.median(c/a for a,c in zip(rows["A"],rows["C"])),4))
    out[":".join(k)]=dict(wire=w,metrics=metrics)
print(json.dumps(out,indent=2))
