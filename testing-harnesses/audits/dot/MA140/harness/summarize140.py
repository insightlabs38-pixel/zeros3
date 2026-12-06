from collections import defaultdict
from pathlib import Path
from statistics import median
import argparse

ap=argparse.ArgumentParser()
ap.add_argument("log",type=Path)
ap.add_argument("--partial",action="store_true")
args=ap.parse_args()
rows={}
proofs=defaultdict(set)
for l in args.log.read_text().splitlines():
    if l.startswith("PAIR140 "):
        _,corpus,round_,v,policy,load,duty=l.split()
        key=(corpus,policy,load,duty,v,round_)
    if l.startswith("ONLINE140\t"):
        _,p,load_,d,*m,identity=l.split("\t")
        assert (p,load_,d)==(policy,load,duty)
        assert key not in rows
        bg,first,pack,records,written,retired,pace,yield_,fg,p99=map(int,m)
        assert bg>=first>0 and pack and records>=128
        rows[key]=(bg,first,pace,yield_,fg,p99)
        proofs[corpus,policy,load,duty].add((pack,records,written,retired,identity))
if not args.partial:
    assert len(rows)==78,len(rows)
assert all(len(z)==1 for z in proofs.values()), {k:z for k,z in proofs.items() if len(z)>1}
print("corpus policy load duty mode n bg_ms wall_ratio first_record_ms first_ratio pace_ms yield_ms fg_n p99_ms p99_ratio")
for case in sorted({k[:5] for k in rows}):
    x=[rows[k] for k in rows if k[:5]==case]
    pairs=[(k,(*k[:4],"base",k[-1])) for k in rows if k[:5]==case and (*k[:4],"base",k[-1]) in rows]
    if not pairs: continue
    m=lambda c:round(median(z[c] for z in x)/1000,3)
    r=lambda c:round(median(rows[k][c]/max(1,rows[b][c]) for k,b in pairs),3)
    print(*case,len(pairs),m(0),r(0),m(1),r(1),m(2),m(3),round(median(z[4] for z in x)),m(5),r(5))
