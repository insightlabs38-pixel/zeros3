from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
    if "MA876 cap=" not in line:continue
    p=dict(z.split("=",1) for z in line.split("MA876 ",1)[1].split())
    m[int(p["cap"]),p["lane"]][int(p["r"]),int(p["arm"])]=p
assert len(m)==12
for (cap,lane),v in sorted(m.items()):
    assert len(v)==27
    assert all(int(v[r,a]["hits"])+int(v[r,a]["misses"])==64 for r in range(9) for a in (1,2))
    print(cap,lane)
    for a in (1,2):
        print("  ratio mode",a,*(round(median(int(v[r,a][x])/int(v[r,0][x]) for r in range(9)),3) for x in ("cpu","wall","B","N")),
            "CPUwins",sum(int(v[r,a]["cpu"])<int(v[r,0]["cpu"]) for r in range(9)))
    for arm in (0,1,2):
        print(" ",arm,*(f"{metric}={median(int(v[r,arm][metric]) for r in range(9))}" for metric in ("hits","misses","plan","cost","objects","roots","plans")))
