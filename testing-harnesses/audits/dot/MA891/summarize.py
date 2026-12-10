from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
 if "MA891 cap=" not in line:continue
 v=dict(x.split("=",1) for x in line.split("MA891 ",1)[1].split())
 m[int(v["cap"]),v["lane"]][int(v["r"]),int(v["arm"])]=v
assert len(m)==9
for k,v in sorted(m.items()):
 assert len(v)==14
 yes=["cpu","wall","B","N","peer50","peer95"]
 if int(v[0,0]["sst"])>0:yes+=["sst50","sst95"]
 print(k,*(f"{p}={median(int(v[r,1][p])/int(v[r,0][p]) for r in range(7)):.3f}" for p in yes),
       "peer_p95_wins",sum(int(v[r,1]["peer95"])<int(v[r,0]["peer95"]) for r in range(7)),
       "hits",median(int(v[r,1]["hits"]) for r in range(7)))
