from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
    if "MA888 cap=" not in line:continue
    q=dict(x.split("=",1) for x in line.split("MA888 ",1)[1].split())
    m[int(q["cap"]),q["lane"]][int(q["r"]),int(q["arm"])]=q
assert len(m)==12
for key,v in sorted(m.items()):
    assert len(v)==14 and len({p["other"] for p in v.values()})==1
    print(key,"CPU/wall/B/N/peer ratio",*(round(median(int(v[r,1][x])/int(v[r,0][x]) for r in range(7)),3) for x in ("cpu","wall","B","N","peer_us")))
    print("cpu wins",sum(int(v[r,1]["cpu"])<int(v[r,0]["cpu"]) for r in range(7)),"peer wins",sum(int(v[r,1]["peer_us"])<int(v[r,0]["peer_us"]) for r in range(7)),
          "hits",median(int(v[r,1]["hits"]) for r in range(7)),"swaps",median(int(v[r,1]["swaps"]) for r in range(7)),
          "reps",tuple(median(int(v[r,a]["reps"]) for r in range(7)) for a in (0,1)),
          "charged",median(int(v[r,1]["plan"]) for r in range(7)))
