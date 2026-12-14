#!/usr/bin/env python3
"""Print paired candidate/reference ratios after enforcing exact log cohorts."""
import argparse
import json
import pathlib
import re
import statistics

p=argparse.ArgumentParser()
p.add_argument("logs",nargs="+",type=pathlib.Path)
p.add_argument("--tag",required=True)
p.add_argument("--counts",type=int,required=True)
p.add_argument("--metrics",required=True,help="Comma-separated numeric measurement keys")
p.add_argument("--proof",required=True,help="Comma-separated equal proof keys")
p.add_argument("--arms",required=True,help="Comma-separated paired arm IDs, zero is reference")
a=p.parse_args()
rows={}
pattern=re.compile(r"([a-zA-Z_][a-zA-Z_0-9]*)=([^\s]+)")
for path in a.logs:
    logs=[line for line in path.read_text().splitlines() if a.tag in line]
    if not logs:
        raise SystemExit(f"no matching rows in {path}")
    for line in logs:
        f=dict(pattern.findall(line))
        round_id=f.get("round",path.stem.split("-")[0])
        key=(f["corpus"],round_id,f["arm"])
        if key in rows:
            raise SystemExit(f"duplicated arm {key}")
        rows[key]=f
if len(rows)!=a.counts:
    raise SystemExit(f"count changed: {len(rows)}")
result={}
for cohort in sorted({r[0] for r in rows}):
    by_round=sorted({r[1] for r in rows if r[0]==cohort})
    pairs={}
    for arm in a.arms.split(","):
        data=[(rows[cohort,r,"0"],rows[cohort,r,arm]) for r in by_round]
        if any(x[k]!=y[k] for x,y in data for k in a.proof.split(",")):
            raise SystemExit(f"proof mismatch {cohort} {arm}")
        for k in a.metrics.split(","):
            samples=[(int(x[k]),int(y[k])) for x,y in data]
            if any(x<=0 for x,y in samples):
                raise SystemExit(f"zero or negative reference {cohort} {arm} {k}")
            ratios=[y/x for x,y in samples]
            pairs.setdefault(arm,{})[k]={"pairs":samples,"ratios":ratios,"median":statistics.median(ratios)}
    result[cohort]=pairs
print(json.dumps(result,sort_keys=True,indent=2))
