from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
 if "MA904 name=" not in line:continue
 q=dict(x.split("=",1) for x in line.split("MA904 ",1)[1].split())
 m[q["name"],int(q["width"]),q["whole"]][int(q["r"]),int(q["arm"])]=q
assert len(m) in (14,15)
for k,v in sorted(m.items()):
 assert len(v)==14
 print(k,"reuse",v[0,1]["reuse"],"calls",v[0,1]["calls"],
       "ratio",*(round(median(int(v[r,1][p])/int(v[r,0][p]) for r in range(7)),3) for p in ("cpu","wall","B","N")),
       "cpu wins",sum(int(v[r,1]["cpu"])<int(v[r,0]["cpu"]) for r in range(7)))
