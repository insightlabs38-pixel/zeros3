from pathlib import Path
from statistics import median
import sys
p=Path(sys.argv[1])
print("| Lane | Shape | Kept / deferred | Stat probes / preparations | Path | Allocation MB | CPU ms | Wall ms | Wins alloc/CPU/wall |\n|---|---|---:|---:|---|---:|---:|---:|---:|")
for lane in ("owner-focus","owner-race"):
    groups={}
    for line in (p/"raw"/(lane+".log")).read_text().splitlines():
        if "MA4972 shape=" not in line:continue
        row=dict(x.split("=",1) for x in line.split("MA4972 ",1)[1].split())
        g=groups.setdefault(row.pop("shape"),{})
        d={k:int(v) for k,v in row.items()}
        key=d["r"],d["arm"]
        assert key not in g
        g[key]=d
    assert len(groups)==5
    for group,g in groups.items():
        assert len(g)==24
        assert len({(x["kept"],x["deferred"],x["calls"],x["prepares"]) for x in g.values()})==1
        for arm,title in enumerate(("stock","cached")):
            a=[g[r,x] for r in range(8) for x in ([0,2] if arm==0 else [arm])]
            z=a[0]
            m=[median(d[x] for d in a)/1e6 for x in ("alloc","cpu_ns","ns")]
            win="/".join(str(sum(g[r,arm][k]<min(g[r,0][k],g[r,2][k]) for r in range(8))) for k in ("alloc","cpu_ns","ns")) if arm else "-"
            print(f"| {lane} | {group} | {z['kept']} / {z['deferred']} | {z['calls']} / {z['prepares']} | {title} | {m[0]:.3f} | {m[1]:.3f} | {m[2]:.3f} | {win} |")
