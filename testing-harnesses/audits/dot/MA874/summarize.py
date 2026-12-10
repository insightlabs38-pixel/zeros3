from pathlib import Path
from collections import defaultdict
from statistics import median
lanes=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
    if "MA874 name=" not in line:continue
    d=dict(i.split("=",1) for i in line.split("MA874 ",1)[1].split())
    lanes[d["name"],d["lane"]][int(d["r"]),int(d["arm"])]=d
assert len(lanes)==6
for key,a in sorted(lanes.items()):
    assert len(a)==18 and all(a[r,0]["plain"]==a[r,1]["plain"] for r in range(9))
    print(*key, "blocks",a[0,0]["blocks"],"plain",a[0,0]["plain"],
          "ratio CPU/wall/B/N", *(round(median(int(a[r,1][m])/int(a[r,0][m]) for r in range(9)),3) for m in ("cpu","wall","B","N")),
          "CPU wins",sum(int(a[r,1]["cpu"])<int(a[r,0]["cpu"]) for r in range(9)))
