from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
 if "MA896 cap=" not in line:continue
 q=dict(x.split("=",1) for x in line.split("MA896 ",1)[1].split())
 m[int(q["cap"]),int(q["gap"]),q["lane"]][int(q["r"]),int(q["arm"])]=q
assert len(m)==8
for k,v in sorted(m.items()):
 assert len(v)==18
 print(k)
 for arm,base in ((1,0),(2,0),(2,1)):
    print(arm,base,*(f"{p}={median(int(v[r,arm][p])/max(1,int(v[r,base][p])) for r in range(6)):.3f}" for p in ("cpu","B","peer_t50","peer_t95","sst_t50","sst_t95")),
          "queue95 us",*(f"{x}={round(median(int(v[r,arm][x]) for r in range(6)))}" for x in ("peer_q95","sst_q95")),
          "hits",median(int(v[r,arm]["hits"]) for r in range(6)), "plan",median(int(v[r,arm]["plan"]) for r in range(6)),
          "peer p50 wins",sum(int(v[r,arm]["peer_t50"])<int(v[r,base]["peer_t50"]) for r in range(6)))
