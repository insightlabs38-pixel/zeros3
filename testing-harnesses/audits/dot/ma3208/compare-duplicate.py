#!/usr/bin/env python3
import json
from pathlib import Path
import re
from statistics import median
rows={}
for line in Path("ma3208/raw/measurements.txt").read_text().splitlines():
 d=dict(re.findall(r"(\w+)=([^\s]+)",line))
 key=(d["corpus"],int(d["round"]),int(d["arm"]))
 assert key not in rows
 rows[key]=d
assert len(rows)==72
out={}
for c in sorted({x for x,_,_ in rows}):
 pairs=[(rows[c,r,1],rows[c,r,2])for r in range(6)]
 assert all(a["exact"]==b["exact"] and a["payload"]==b["payload"] for a,b in pairs)
 out[c]={}
 for m in ("elapsed_ns","cpu_ns","alloc"):
  v=[int(a[m])/int(b[m]) for a,b in pairs]
  out[c][m]={"median":median(v),"candidate_wins":sum(x<1 for x in v),"ratios":v}
print(json.dumps(out,sort_keys=True,indent=2))
