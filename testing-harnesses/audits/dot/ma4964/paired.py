from pathlib import Path
import sys
import statistics
stage=Path(sys.argv[1])
print("| Lane | Geometry | Retired | Arm | Visited | Allocation bytes | CPU us | Wall us | CPU / wall wins |\n|---|---|---:|---|---:|---:|---:|---:|---:|")
for lane in ("owner-focus","owner-race"):
    shapes={}
    for line in (stage/"raw"/f"{lane}.log").read_text().splitlines():
        token="MA4964 "
        if token not in line:continue
        terms=dict(w.split("=") for w in line.split(token,1)[1].split())
        shape=terms.pop("shape")
        terms={k:int(v) for k,v in terms.items()}
        name=terms["r"],terms["arm"]
        g=shapes.setdefault(shape,{})
        assert name not in g
        g[name]=terms
    assert len(shapes)==5
    for shape,g in shapes.items():
        assert len(g)==24
        assert len({a["retired"] for a in g.values()})==1
        for arm,label in enumerate(("stock","directory")):
            records=[g[r,a] for r in range(8) for a in ([0,2] if arm==0 else [arm])]
            vals=[statistics.median(d[k] for d in records)/n for k,n in (("alloc",1),("cpu_ns",1000),("ns",1000))]
            wins="/".join(str(sum(g[r,arm][k]<min(g[r,0][k],g[r,2][k]) for r in range(8))) for k in ("cpu_ns","ns")) if arm else "-"
            print("|",lane,"|",shape,"|",records[0]["retired"],"|",label,"|",records[0]["visits"],"|"," | ".join(f"{m:.3f}" for m in vals),"|",wins,"|")
