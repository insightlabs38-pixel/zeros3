"""Transform the isolated paired benchmark logs into checkable tables."""
import csv
from pathlib import Path
import re,statistics,sys
root=Path(sys.argv[1])
out=Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
rows={}
variants=("reader","prefix","both","frame","frame-lazy","fse","fse-skip")
for p in root.glob("b-*.log"):
    name=re.fullmatch(r"b-(reader|prefix|both|frame-lazy|frame|fse-skip|fse)-(\d+)-([a-z-]+)\.log",p.name)
    if not name:continue
    arm,rep,lane=name[1],int(name[2]),name[3]
    if len(sys.argv)>3 and arm not in sys.argv[3:]:continue
    data=p.read_text()
    if "\nPASS\n" not in data: raise SystemExit(f"incomplete: {p}")
    for line in data.splitlines():
        x=line.split()
        if not x or not x[0].startswith("BenchmarkLR28"):continue
        m={k:float(v) for v,k in zip(x[2::2],x[3::2])}
        key=(arm,x[0],rep,lane)
        assert key not in rows
        rows[key]=int(x[1]),m["ns/op"],int(m["B/op"]),int(m["allocs/op"]),int(m.get("seq/op",0))
with (out/"samples.csv").open("w") as f:
    w=csv.writer(f,lineterminator="\n");w.writerow(["candidate","case","rep","lane","n","ns_per_op","bytes_per_op","allocs_per_op","seq_per_op"])
    for k,v in sorted(rows.items()):w.writerow([*k,*v])
with (out/"paired.csv").open("w") as f:
    w=csv.writer(f,lineterminator="\n")
    w.writerow(["candidate","case","pairs","stock_ns","candidate_ns","paired_median_pct","paired_min_pct","paired_max_pct","stock_B","candidate_B","stock_alloc","candidate_alloc","seq_per_op"])
    for arm,case in sorted({k[:2] for k in rows}):
        base="frame-stock" if arm.startswith("frame") else "fse-stock" if arm.startswith("fse") else "stock"
        a=[rows[arm,case,r,arm] for r in range(1,6)]
        b=[rows[arm,case,r,base] for r in range(1,6)]
        delta=[100*(hi[1]/lo[1]-1) for lo,hi in zip(b,a)]
        w.writerow([arm,case,5,*[statistics.median(x[1] for x in v) for v in (b,a)],*[round(x,2) for x in (statistics.median(delta),min(delta),max(delta))],*[statistics.median(x[i] for x in v) for i in (2,3) for v in (b,a)],a[0][4]])
