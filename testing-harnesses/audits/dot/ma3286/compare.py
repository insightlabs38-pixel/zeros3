"""Summarize exact repeat triplets; reject duplicate/incomplete receipts."""
from pathlib import Path
import argparse
import json
import re
import statistics

def summarize(paths):
    rows={}
    pending=None
    pattern=re.compile(r"(\w+)=([^\s]+)")
    for p in paths:
        assert pending is None
        for line in p.read_text().splitlines():
            if "MA3284 exact scenario=" in line:
                assert pending is None
                pending=dict(pattern.findall(line))
            if "MA3286 paired round=" in line:
                assert pending is not None
                d=dict(pattern.findall(line))
                shape,delay,round_id,arm=(d["shape"],d["delay_ms"],int(d["round"]),int(d["arm"]))
                k=(shape,delay,round_id,arm)
                assert k not in rows and pending["scenario"]==shape and pending["origin_delay_ms"]==delay
                assert int(pending["replies"]) == (8 if shape=="unique-spread" else 16)
                rows[k]=pending
                pending=None
    assert pending is None and rows
    summary={}
    for shape,delay in sorted({(k[0],k[1]) for k in rows}):
        s=summary[shape+"-"+delay]={}
        for metric in ("calls","bodies","ranges","p50","max"):
            trip=[[int(rows[shape,delay,r,a][metric]) for a in range(3)] for r in range(5)]
            s[metric]={"median":[statistics.median(t[a] for t in trip) for a in range(3)],
                       "better_than_both":sum(t[1]<min(t[0],t[2]) for t in trip),
                       "worse_than_both":sum(t[1]>max(t[0],t[2]) for t in trip)}
    return summary

p=argparse.ArgumentParser(description=__doc__)
p.add_argument("logs", nargs="+", type=Path)
a=p.parse_args()
print(json.dumps(summarize(a.logs),sort_keys=True,indent=2))
