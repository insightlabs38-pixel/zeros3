from pathlib import Path
import sys
from statistics import median
root=Path(sys.argv[1])
print("| Lane | Owners | Arm | Bytes/op | CPU ms/burst | Wall ms/burst | Wins alloc/CPU/wall |\n|---|---|---|---:|---:|---:|---:|")
for lane in ("owner-focus","owner-race"):
    rows={}
    for line in (root/"raw"/(lane+".log")).read_text().splitlines():
        token="MA4974 shape="
        if token not in line:continue
        terms=dict(x.split("=",1) for x in line.split("MA4974 ",1)[1].split())
        g=rows.setdefault(terms.pop("shape"),{})
        t={k:int(v) for k,v in terms.items()}; key=t["r"],t["arm"]
        assert key not in g
        g[key]=t
    assert len(rows)==10
    for shape,g in rows.items():
        assert len(g)==30
        for arm,label in enumerate(("stock","digest stack","keys ≤8","keys ≤64")):
            v=[g[r,a] for r in range(6) for a in ([0,4] if arm==0 else [arm])]
            size, cpu, wall=[median(x[field] for x in v)/scale for field,scale in (("alloc",v[0]["requests"]),("cpu_ns",1e6),("ns",1e6))]
            wins="/".join(str(sum(g[r,arm][k]<min(g[r,0][k],g[r,4][k]) for r in range(6))) for k in ("alloc","cpu_ns","ns")) if arm else "-"
            print(f"| {lane} | {shape[1:]} | {label} | {size:.2f} | {cpu:.3f} | {wall:.3f} | {wins} |")
