import argparse
from pathlib import Path
from collections import defaultdict
from statistics import median

ap=argparse.ArgumentParser();ap.add_argument("log",type=Path);ap.add_argument("--partial",action="store_true");args=ap.parse_args()
rows={}; proof=defaultdict(set)
for l in args.log.read_text().splitlines():
    if l.startswith("QUIET140 "):
        _,round_,mode,shape=l.split()
    if l.startswith("ONLINE140\t"):
        _,policy,load,duty,*nums,pack=l.split("\t")
        assert shape.startswith(policy+":"+load+":") and (shape,round_,mode) not in rows
        bg,first,packs,n,b,retired,pace,yield_,fg,p99=map(int,nums)
        rows[shape,round_,mode]=(bg,first,p99)
        proof[shape].add((packs,n,b,retired,fg,pack))
assert all(len(p)==1 for p in proof.values()),proof
if not args.partial:
    assert len(rows)==40,len(rows)
print("policy shape cpus n bg_base_ms bg_count_ms bg_ratio first_base_ms first_count_ms first_ratio p99_base_ms p99_count_ms p99_ratio")
for shape in sorted({s for s,_,_ in rows}):
    pairs=[(a,rows[s,i,"base"]) for (s,i,v),a in rows.items() if s==shape and v=="count" and (s,i,"base") in rows]
    if not pairs:continue
    print(*shape.split(":"),len(pairs),*[k for col in range(3) for k in (
          round(median(b[col] for a,b in pairs)/1000,3),round(median(a[col] for a,b in pairs)/1000,3),
          round(median(a[col]/max(b[col],1) for a,b in pairs),3))])
