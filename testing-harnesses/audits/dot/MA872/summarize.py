from collections import defaultdict
from pathlib import Path
from statistics import median
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
    if "MA872 name=" not in line:continue
    q=dict(x.split("=",1) for x in line.split("MA872 ",1)[1].split())
    m[q["name"],int(q["gc"])][int(q["r"]),int(q["arm"])]=q
assert len(m)==6
for k,v in m.items():
    assert len(v)==36 and len({p["rep"] for p in v.values()})==1
    print(k)
    for arm in range(1,4):
        print(arm,*(round(median(int(v[r,arm][i])/int(v[r,0][i]) for r in range(9)),3) for i in ("cpu","wall","B","N")),
              "CPU wins",sum(int(v[r,arm]["cpu"])<int(v[r,0]["cpu"]) for r in range(9)),
              "GCs",sum(int(v[r,arm]["numgc"]) for r in range(9)),"baseline GCs",sum(int(v[r,0]["numgc"]) for r in range(9)))
