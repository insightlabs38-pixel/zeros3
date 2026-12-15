#!/usr/bin/env python3
"""Summarize only complete, explicitly indexed native comparison pairs."""
import argparse
from collections import defaultdict
import json
from pathlib import Path
import re
from statistics import median

p=argparse.ArgumentParser(description=__doc__)
p.add_argument("receipt",type=Path)
p.add_argument("--marker",required=True,help="literal prefix on all counted rows")
p.add_argument("--arm",default="mode")
p.add_argument("--baseline",default="0")
p.add_argument("--compare",required=True)
p.add_argument("--pair",default="round")
p.add_argument("--group",action="append",default=[])
p.add_argument("--normalizer")
p.add_argument("--metric",action="append",required=True)
a=p.parse_args()
if a.baseline==a.compare:
    p.error("baseline and candidate must be different")
groups=defaultdict(lambda:defaultdict(dict))
for i,line in enumerate(a.receipt.read_text().splitlines(),1):
    if a.marker not in line:continue
    fields=dict(re.findall(r"(?:^|\s)([a-zA-Z][a-zA-Z0-9_]*)=([^\s]+)",line.split(a.marker,1)[1]))
    try:
        mode=fields[a.arm]
        if mode not in (a.baseline,a.compare):continue
        group=tuple(fields[x] for x in a.group)
        row=groups[group][fields[a.pair]]
        if mode in row:raise ValueError(f"duplicate arm {mode}")
        scale=int(fields[a.normalizer]) if a.normalizer else 1
        if scale<=0:raise ValueError("nonpositive normalizer")
        row[mode]=tuple(int(fields[x])/scale for x in a.metric)
    except (KeyError,ValueError) as e:
        p.error(f"{a.receipt}:{i}: {e}")
if not groups:
    p.error("no paired data")
out=[]
for group,pairs in sorted(groups.items()):
    out_row={k:v for k,v in zip(a.group,group)}
    out_row["pairs"]=len(pairs)
    for pair,row in pairs.items():
        if set(row)!={a.baseline,a.compare}:
            p.error(f"incomplete pair {group}/{pair}: found {sorted(row)}")
    for i,m in enumerate(a.metric):
        b=[r[a.baseline][i] for r in pairs.values()]
        c=[r[a.compare][i] for r in pairs.values()]
        out_row[m]={
            "baseline_median":median(b),
            "candidate_median":median(c),
            "paired_median_delta":median(y-x for x,y in zip(b,c)),
            "candidate_lower":sum(y<x for x,y in zip(b,c)),
            "exact_ties":sum(y==x for x,y in zip(b,c)),
        }
    out.append(out_row)
print(json.dumps(out,indent=2,allow_nan=False))
