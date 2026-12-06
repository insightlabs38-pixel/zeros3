from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
root=Path(sys.argv[1])
def same_by_group(f):
    d=defaultdict(set)
    for k,v in f.items():d[k[:3]].add(v)
    assert all(len(x)==1 for x in d.values())
def pairs(rows,k,control,other):
    return [(v,rows[(*k,r,control)]) for (*c,r,m),v in rows.items() if tuple(c)==k and m==other]
def report(p,ind):
    return round(median(v[ind]/base[ind] for v,base in p),3)
grid={};proof={}
for line in (root/"grid.log").read_text().splitlines():
    if line.startswith("PAIR143 "):
        _,r,mode,s,path,w=line.split()
    if line.startswith("STAGE143\t"):
        _,a,b,c,width,n,d,o,us,alloc,ident=line.split("\t")
        assert (a,b,c,width)==(mode,s,path,w)
        grid[s,path,w,r,mode]=int(o),int(us),int(alloc)
        proof[s,path,w,r,mode]=n,d,ident
assert len(grid)==180
same_by_group(proof)
print("grid: shape path width dictionary-records baseline-opens handle-opens operator-wall allocation")
for k in sorted({k[:3] for k in grid}):
    p=pairs(grid,k,"open","handle")
    n,d,key=next(v for a,v in proof.items() if a[:3]==k)
    print(*k,d,median(y[0] for x,y in p),median(x[0] for x,y in p),report(p,1),report(p,2))
for file,tag,controls,expected in [
    ("quiet.log","QUIET143",("open","handle"),72),
    ("nil-control.log","NIL143",("legacy","current"),96),
]:
    rows={}
    ids=defaultdict(set)
    pth=root/file
    if not pth.exists(): continue
    for l in pth.read_text().splitlines():
        if l.startswith(tag+"\t"):
            _,kind,gc,r,mode,us,alloc,*id=l.split("\t")
            rows[kind,gc,r,mode]=int(us),int(alloc)
            if id:ids[kind].add(id[0])
    assert len(rows)==expected and all(len(v)==1 for v in ids.values())
    print(file, "path gc n baseline_us candidate_us wall allocation")
    for k in sorted({k[:2] for k in rows}):
        p=pairs(rows,k,*controls)
        print(*k,len(p),median(y[0] for x,y in p),median(x[0] for x,y in p),report(p,0),report(p,1))
