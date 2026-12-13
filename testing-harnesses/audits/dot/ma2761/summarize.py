#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import json,re,sys
data=defaultdict(dict)
for ln in Path(sys.argv[1]).read_text().splitlines():
 if "MA2761 shape=" not in ln: continue
 d=dict(re.findall(r"(\w+)=(\w+)",ln))
 shape, arm, pair=(d.pop(k) for k in ("shape","arm","pair"))
 assert (arm,pair) not in data[shape]
 data[shape][arm,pair]=d
assert set(data)=={"live","retire"}
out={}
for shape, rows in sorted(data.items()):
 assert len(rows)==12
 a=[rows["owner",str(i)] for i in range(6)]
 b=[rows["guard",str(i)] for i in range(6)]
 same={}
 for k in ("signed","retained","sha256","group_bytes","groups","dropped"):
  s={r[k] for r in a+b}
  assert len(s)==1, (shape,k,s)
  same[k]=s.pop()
 stats={}
 for k in ("elapsed_ns","cpu_ns","alloc","copied","moved_groups"):
  x,y=([int(r[k]) for r in z] for z in (a,b))
  stats[k]={"owner":x,"guard":y,"owner_median":median(x),"guard_median":median(y),
          "paired_ratio":median([j/i for i,j in zip(x,y)]) if min(x)>0 else None,
          "wins":sum(j<i for i,j in zip(x,y))}
 if shape=="live":
  assert not any(stats["copied"]["guard"]) and min(stats["copied"]["owner"])>0
 out[shape]={"exact":same,"metrics":stats}
print(json.dumps(out,indent=2,sort_keys=True))
