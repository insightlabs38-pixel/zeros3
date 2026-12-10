from collections import defaultdict
from pathlib import Path
from statistics import median
base=Path(__file__).parent/"raw"
m=defaultdict(dict)
for track in ("matrix.log","holdout.log","holdout-rest.log"):
 for line in (base/track).read_text().splitlines():
  if "MA895 name=" not in line:continue
  q=dict(x.split("=",1) for x in line.split("MA895 ",1)[1].split())
  m[q["name"]][int(q["r"]),int(q["arm"])]=q
assert len(m)==9
for k,v in m.items():
 assert len(v)==21 and len({a["rep"] for a in v.values()})==1
 print(k,"blocks",v[0,0]["blocks"])
 for arm in (1,2):
  z=median(int(v[r,arm]["cpu"])/int(v[r,0]["cpu"]) for r in range(7))
  print(arm,"cpu",round(z,3),"B",round(median(int(v[r,arm]["B"])/int(v[r,0]["B"]) for r in range(7)),3),
        "wins",sum(int(v[r,arm]["cpu"])<int(v[r,0]["cpu"]) for r in range(7)),"gate",v[0,arm]["gate"])
