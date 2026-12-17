from pathlib import Path
import statistics
import sys
stage=Path(sys.argv[1])
print("| Lane | Geometry | Eligible | Selected objects | Path | Allocated MB | CPU ms | Wall ms | Wins allocation / CPU / wall |\n|---|---|---:|---:|---|---:|---:|---:|---:|")
for lane in ("owner-focus","owner-race"):
    shapes={}
    for line in (stage/"raw"/f"{lane}.log").read_text().splitlines():
        token="MA4954 "
        if token not in line:continue
        terms=dict(w.split("=") for w in line.split(token,1)[1].split())
        shape=terms.pop("shape")
        terms={k:int(v) for k,v in terms.items()}
        name=terms["r"],terms["arm"]
        g=shapes.setdefault(shape,{})
        assert name not in g
        g[name]=terms
    assert len(shapes)==7
    for shape,g in shapes.items():
        assert len(g)==32
        assert len({(a["count"],a["selected"]) for a in g.values()})==1
        for arm,label in enumerate(("stock","presize","linked+presize")):
            records=[g[r,a] for r in range(8) for a in ([0,3] if arm==0 else [arm])]
            metrics=[statistics.median(d[k] for d in records)/1e6 for k in ("alloc","cpu_ns","ns")]
            wins="/".join(str(sum(g[r,arm][k]<min(g[r,0][k],g[r,3][k]) for r in range(8))) if arm else "controls" for k in ("alloc","cpu_ns","ns"))
            print("|",lane,"|",shape,"|",records[0]["count"],"|",records[0]["selected"],"|",label,"|"," | ".join(f"{m:.3f}" for m in metrics),"|",wins,"|")
