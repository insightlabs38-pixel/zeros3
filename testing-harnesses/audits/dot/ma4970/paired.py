from pathlib import Path
from statistics import median
import sys
p=Path(sys.argv[1])
print("| Lane | Scenario | Path | Roots / cohort lookups | Packs / held / pending | Allocation MB | CPU ms | Wall ms | Wins alloc/CPU/wall |\n|---|---|---|---:|---:|---:|---:|---:|---:|")
for lane in ("owner-focus","owner-race"):
    groups={}
    for line in (p/"raw"/(lane+".log")).read_text().splitlines():
        if "MA4970 shape=" not in line:continue
        row=dict(x.split("=",1) for x in line.split("MA4970 ",1)[1].split())
        g=groups.setdefault(row.pop("shape"),{})
        d={k:int(v) for k,v in row.items()}
        key=d["r"],d["arm"]
        assert key not in g
        g[key]=d
    assert len(groups)==5
    for group,g in groups.items():
        assert len(g)==20
        assert len({(d["packs"],d["held"],d["pending"],d["bundles"]) for d in g.values()})==1
        for arm,title in enumerate(("stock","nonnull no-op","nil")):
            a=[g[r,x] for r in range(5) for x in ([0,3] if arm==0 else [arm])]
            z=a[0]
            assert len({(d["roots"],d["lookups"]) for d in a})==1
            m=[median(d[x] for d in a)/1e6 for x in ("alloc","cpu_ns","ns")]
            win="/".join(str(sum(g[r,arm][k]<min(g[r,0][k],g[r,3][k]) for r in range(5))) for k in ("alloc","cpu_ns","ns")) if arm else "-"
            print(f"| {lane} | {group} | {title} | {z['roots']} / {z['lookups']} | {z['packs']} / {z['held']} / {z['pending']} | {m[0]:.3f} | {m[1]:.3f} | {m[2]:.3f} | {win} |")
