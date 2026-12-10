from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
    if "MA871 cap=" not in line:continue
    p=dict(z.split("=",1) for z in line.split("MA871 ",1)[1].split())
    m[int(p["cap"]),p["lane"]][int(p["r"]),int(p["arm"])]=p
assert len(m)==6
for (cap,lane),v in sorted(m.items()):
    assert len(v)==14
    assert all(int(v[r,1]["hits"])+int(v[r,1]["misses"])==64 for r in range(7))
    print(cap,lane,"ratio",*(round(median(int(v[r,1][x])/int(v[r,0][x]) for r in range(7)),3) for x in ("cpu","wall","B","N")),
          "CPUwins",sum(int(v[r,1]["cpu"])<int(v[r,0]["cpu"]) for r in range(7)))
    for arm in (0,1):
        print(" ",arm,*(f"{metric}={median(int(v[r,arm][metric]) for r in range(7))}" for metric in ("hits","misses","plan","cost","objects","roots","plans")))
