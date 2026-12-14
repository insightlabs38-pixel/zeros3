#!/usr/bin/env python3
import json
from pathlib import Path
import re
from statistics import median
import sys

rows={}
for line in Path(sys.argv[1]).read_text().splitlines():
    if "MA3165_LANE " not in line:
        continue
    r={k:int(v) for k,v in re.findall(r"(\w+)=([0-9]+)",line)}
    key=tuple(r[k] for k in ("rtt","workers","round","arm"))
    assert key not in rows
    rows[key]=r
assert len(rows)==60
out={}
for rtt in (0,25):
    for w in (1,2):
        t=[[rows[rtt,w,i,a] for a in range(3)] for i in range(5)]
        pairs=[v[1]["ns"]/v[0]["ns"] for v in t]
        same=[v[2]["ns"]/v[0]["ns"] for v in t]
        count=sum(p<1 for p in pairs)
        out[f"{rtt}:{w}"]={"candidate_ratio":median(pairs),"same_path_ratio":median(same),
                   "faster_pairs":count,"replay_only_gate":rtt==25 and median(pairs)<=.85 and median(same)>.90 and count>=4,
                   "origin_GETs":[v["gets"] for v in t[0]],"wire_bytes":[v["wire"] for v in t[0]],
                   "max_group_reserve":max(v[1]["reserve"] for v in t)}
print(json.dumps(out,indent=2))
