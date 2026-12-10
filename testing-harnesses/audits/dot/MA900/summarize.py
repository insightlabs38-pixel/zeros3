from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
 if "MA900 name=" not in line:continue
 q=dict(x.split("=",1) for x in line.split("MA900 ",1)[1].split())
 m[q["name"],q["lane"]][int(q["r"]),int(q["arm"])]=q
assert len(m)==6
for k,v in sorted(m.items()):
 assert len(v)==14
 print(k,"pages",v[0,0]["pages"],"split",v[0,0]["split"],"page",v[0,0]["ps"])
 for a in (1,):
    print(a,*(round(median(int(v[r,a][p])/int(v[r,0][p]) for r in range(7)),3) for p in ("cpu","wall","B","N")),
          "CPU wins",sum(int(v[r,a]["cpu"])<int(v[r,0]["cpu"]) for r in range(7)),"nodes",v[0,a]["nodes"],"roster",v[0,a]["roster"])
