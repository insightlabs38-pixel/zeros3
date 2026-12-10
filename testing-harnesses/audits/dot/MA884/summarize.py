from collections import defaultdict
from pathlib import Path
from statistics import median
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
    if "MA884 name=" not in line:continue
    q=dict(x.split("=",1) for x in line.split("MA884 ",1)[1].split())
    k=q["name"],int(q["width"])
    m[k][int(q["r"]),int(q["arm"])]=q
assert len(m) in (9,10) and len({n for n,_ in m})==5
for k,v in sorted(m.items()):
    assert len(v)==21 and len({p["rep"] for p in v.values()})==1 and all(int(p["calls"])==12 for p in v.values())
    print(k,"blocks",v[0,0]["blocks"])
    for arm,base in ((1,0),(2,0),(2,1)):
        print(arm,base,*(round(median(int(v[r,arm][i])/int(v[r,base][i]) for r in range(7)),3) for i in ("cpu","wall","B","N")),
              "CPU wins",sum(int(v[r,arm]["cpu"])<int(v[r,base]["cpu"]) for r in range(7)))
