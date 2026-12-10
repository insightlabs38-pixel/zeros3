from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
    if "MA886 name=" not in line:continue
    q=dict(x.split("=",1) for x in line.split("MA886 ",1)[1].split())
    m[q["name"]][int(q["r"]),int(q["arm"])]=q
assert len(m)==4
for k,v in m.items():
    assert len(v)==18
    print(k,"baseline",*(f"{p}={v[0,0][p]}" for p in ("snappy","explicit","go","cpp","cpp15","recipe","proxy")))
    print(" nopredict ratio",*(round(median(int(v[r,1][p])/int(v[r,0][p]) for r in range(9)),3) for p in ("cpu","wall","B","N","recipe","proxy")),
          "CPU wins",sum(int(v[r,1]["cpu"])<int(v[r,0]["cpu"]) for r in range(9)))
