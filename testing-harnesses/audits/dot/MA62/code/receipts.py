#!/usr/bin/env python3
import re,csv,sys,statistics
from pathlib import Path
cl=sys.argv[1]
if cl=="stack":
    pre="stack"
    variants=["scope-lazy","scope-oracle"]
    name="BenchmarkMA62Scope"
elif cl=="signature":
    pre="sigbench"
    variants=["signature"]
    name="BenchmarkMA62SettledSignature"
elif cl=="signature-gated":
    pre="siggated"
    variants=["signature","signature-gated"]
    name="BenchmarkMA62SettledSignature"
elif cl=="native":
    rx=re.compile(r"MA62TIMING family=(\S+) lane=(\S+) loops=(\d+) ns=(\d+) bytes=(\d+) allocs=(\d+) plan=(\S+) options=(\S+)")
    out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
    out.writerow(["family","lane","variant","pairs","stock_ns","variant_ns","median_ratio","min_ratio","max_ratio","stock_B","variant_B","stock_allocs","variant_allocs","plan_options"])
    for family in ("text-wide","ladder-wide","group-true"):
        for lane in ("report","local","global"):
            variant="report-features" if lane=="report" else "selected"
            pairs=[]
            for i in range(1,4):
                got=[]
                for m in ("stock",variant):
                    rows=rx.findall(Path(f"raw/timing-{family}-{m}-{i}.txt").read_text())
                    cols=[x for x in rows if x[0]==family and x[1]==lane]
                    assert len(cols)==1,(m,i,family,lane,cols)
                    got.append(cols[0])
                a,b=got
                assert a[2]==b[2] and a[6:]==b[6:],(family,lane,i,a,b)
                pairs.append(tuple(tuple(map(int,x[3:6])) for x in got))
            r=[b[0]/a[0] for a,b in pairs]
            m=lambda idx,j:statistics.median(x[idx][j] for x in pairs)
            out.writerow([family,lane,variant,len(pairs),m(0,0),m(1,0),*(round(y,4) for y in (statistics.median(r),min(r),max(r))),m(0,1),m(1,1),m(0,2),m(1,2),":".join(b[6:])])
    raise SystemExit(0)
else:
    raise SystemExit("invalid family")
rx=re.compile(name+r"/(\S+)\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op")
all={}
for i in range(1,5):
    for v in ("stock",*variants):
        for k,it,ns,mem,al in rx.findall(Path(f"raw/{pre}-{v}-{i}.txt").read_text()):
            all[v,i,k]=tuple(map(float,(ns,mem,al)))
out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
out.writerow(["case","variant","pairs","stock_ns","variant_ns","median_ratio","min_ratio","max_ratio","stock_B","variant_B","stock_allocs","variant_allocs"])
for k in sorted({key[2] for key in all}):
    for v in variants:
        p=[(all["stock",i,k],all[v,i,k]) for i in range(1,5)]
        r=[b[0]/a[0] for a,b in p]
        m=lambda idx,j:statistics.median(x[idx][j] for x in p)
        out.writerow([k,v,len(p),m(0,0),m(1,0),*(round(y,4) for y in (statistics.median(r),min(r),max(r))),m(0,1),m(1,1),m(0,2),m(1,2)])
