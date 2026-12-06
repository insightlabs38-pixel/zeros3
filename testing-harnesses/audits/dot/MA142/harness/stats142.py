from collections import defaultdict
from pathlib import Path
from statistics import median
import sys

root=Path(sys.argv[1])
grid={}; proof=defaultdict(set)
for l in (root/"grid.log").read_text().splitlines():
    if l.startswith("PAIR142 "):
        _,r,mode,s,w,t=l.split()
    if l.startswith("PROOF142\t"):
        _,m,tier,shape,width,n,o,us,a,key=l.split("\t")
        assert m==mode and w==width
        grid[s,w,t,r,m]=int(o),int(us),int(a)
        proof[s,w].add((n,key))
assert len(grid)==192 and all(len(v)==1 for v in proof.values())
print("grid: shape width open_count handle_count open_us handle_us paired_ratio")
for s,w in sorted(proof):
    def rows(t):
        return [(a,grid[ss,ww,t,r,"open"]) for (ss,ww,tt,r,m),a in grid.items() if (ss,ww,tt,m)==(s,w,t,"handle")]
    trace,timing=rows("1"),rows("0")
    print(s,w,median(b[0] for a,b in trace),median(a[0] for a,b in trace),
          median(b[1] for a,b in timing),median(a[1] for a,b in timing),round(median(a[1]/b[1] for a,b in timing),3))
wide={}
for l in (root/"wide.log").read_text().splitlines():
    if l.startswith("WIDE142\t"):
        _,tier,s,g,k,mode,us,a,gc=l.split("\t")
        wide[tier,s,g,k,mode]=int(us),int(a),int(gc)
assert len(wide)==240
print("wide: tier shape gc baseline_us handle_us paired_ratio")
for tier,s,g in sorted({k[:3] for k in wide}):
    p=[(v,wide[tier,s,g,k,"open"]) for (t,shape,gc,k,m),v in wide.items()
       if (t,shape,gc,m)==(tier,s,g,"handle")]
    print(tier,s,g,median(b[0] for a,b in p),median(a[0] for a,b in p),round(median(a[0]/b[0] for a,b in p),3))
for logfile in ("loose-grid.log","lazy-grid.log"):
    out={}
    for l in (root/logfile).read_text().splitlines():
        if l.startswith("PAIRLOOSE142 "):
            _,k,w,v=l.split()
        elif l.startswith("LOOSE142\t"):
            _,mode,width,n,us,a=l.split("\t")
            assert mode==v and w==width and n=="96"
            out[w,k,v]=int(us),int(a)
    assert len(out)==48
    print(logfile,"width baseline_alloc stream_alloc paired_wall_ratio")
    for w in sorted({q[0] for q in out},key=int):
        p=[(a,out[w,k,"read"]) for (width,k,v),a in out.items() if width==w and v=="stream"]
        print(w,median(b[1] for a,b in p),median(a[1] for a,b in p),round(median(a[0]/b[0] for a,b in p),3))
