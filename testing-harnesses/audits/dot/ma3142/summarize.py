#!/usr/bin/env python3
import json
import re
from statistics import median
import sys

rows={}
for l in open(sys.argv[1]):
    if "MA3142_LANE " not in l:continue
    m={k:int(v) for k,v in re.findall(r"(\w+)=([0-9]+)",l)}
    rows[m["lane"],m["rep"],m["arm"]]=m
assert len(rows)==48
out={}
for lane in range(4):
    r=[[rows[lane,j,a] for a in (0,3,7,4)] for j in range(3)]
    out[lane]={"keys":r[0][0]["keys"],"examined":r[0][0]["examined"],"selected":r[0][0]["selected"],
       "allocated_bytes":[median(ar[i]["alloc"] for ar in r) for i in range(4)],
       "paired_alloc_ratio":[median(ar[i]["alloc"]/ar[0]["alloc"] for ar in r) for i in (1,2,3)],
       "paired_elapsed_ratio":[median(ar[i]["ns"]/ar[0]["ns"] for ar in r) for i in (1,2,3)]}
print(json.dumps(out,indent=2))
