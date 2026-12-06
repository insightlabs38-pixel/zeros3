from pathlib import Path
from statistics import median
from collections import defaultdict
import argparse

ap=argparse.ArgumentParser()
ap.add_argument("log",type=Path)
ap.add_argument("--partial",action="store_true")
ap.add_argument("--expected",type=int,default=135)
args=ap.parse_args()
rows={}
fixed={}
packs=defaultdict(set)
for l in args.log.read_text().splitlines():
    if l.startswith("PAIR85 "):
        _,corpus,trial,shape,mode=l.split()
        key=(corpus,trial,shape,mode)
    if l.startswith("LR85\t"):
        _,m,s,*vals,pack=l.split("\t")
        assert (s,m)==(shape,mode) and key not in rows
        rows[key]=list(map(int,vals))
        if pack!="-":
            packs[corpus].add(pack)
    if l.startswith("COMMON85\t"):
        _,m,s,*tail=l.split("\t")
        assert (s,m)==(shape,mode) and key not in fixed
        fixed[key]=list(map(int,tail))
assert all(len(p)==1 for p in packs.values()),packs
if not args.partial:
    assert len(rows)==len(fixed)==args.expected,(len(rows),len(fixed))
print("corpus shape mode n bg_ms_p50 bg_ratio_p50 window_p50 window_max yield_ms_p50 common_n common_p95_ms_p50 common_p99_ms_p50 p99_ratio_p50")
for corpus,shape,mode in sorted({(a,s,m) for a,t,s,m in rows}):
    keys=[k for k in rows if (k[0],k[2],k[3])==(corpus,shape,mode) and k in fixed]
    pairs=[(k,(k[0],k[1],k[2],"existing")) for k in keys if (k[0],k[1],k[2],"existing") in fixed]
    if not keys or not pairs:continue
    x=[rows[k] for k in keys]
    tail=[fixed[k] for k in keys]
    m=lambda xs,col:round(median(y[col] for y in xs),3)
    ratio=lambda xs,col:round(median(xs[k][col]/max(1,xs[b][col]) for k,b in pairs),3)
    print(corpus,shape,mode,len(pairs),round(m(x,0)/1000,3),ratio(rows,0),m(x,1),max(y[1] for y in x),
          round(m(x,3)/1000,3),m(tail,0),round(m(tail,2)/1000,3),round(m(tail,3)/1000,3),ratio(fixed,3))
