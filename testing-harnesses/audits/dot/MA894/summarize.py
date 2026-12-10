from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
 if "MA894 cap=" not in line:continue
 q=dict(x.split("=",1) for x in line.split("MA894 ",1)[1].split())
 m[int(q["cap"]),int(q["gap"]),q["lane"]][int(q["r"]),int(q["arm"])]=q
assert len(m)==12
for k,v in sorted(m.items()):
 assert len(v)==14
 print(k,*(f"{p}={median(int(v[r,1][p])/max(1,int(v[r,0][p])) for r in range(7)):.3f}" for p in ("cpu","B","peer_s50","peer_s95","peer_t50","peer_t95","sst_s50","sst_s95","sst_t50","sst_t95")),
       "queue95 in us",*(f"{name}={tuple(median(int(v[r,a][name]) for r in range(7)) for a in (0,1))}" for name in ("peer_q95","sst_q95")),
       "peer e2e p50 wins",sum(int(v[r,1]["peer_t50"])<int(v[r,0]["peer_t50"]) for r in range(7)))
