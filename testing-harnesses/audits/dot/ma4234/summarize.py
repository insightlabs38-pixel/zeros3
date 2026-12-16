#!/usr/bin/env python3
from pathlib import Path
import sys

def parse(p):
    sizes,reads={},{}
    for l in Path(p).read_text().splitlines():
        if "MA4234 family=" in l:
            d=dict(f.split("=",1) for f in l.split("MA4234 ",1)[1].split())
            k=d["family"],d["warm"],d["mode"]
            assert k not in sizes
            sizes[k]=(int(d["zn7_containers"]),int(d["alloc"]),int(d["files"]))
        if "MA4234 load " in l:
            d=dict(f.split("=",1) for f in l.split("MA4234 load ",1)[1].split())
            if d["index"]!="1":
                continue
            k=d["family"],d["warm"],int(d["width"]),d["mode"]
            assert k not in reads
            reads[k]=tuple(int(d[f]) for f in ("packed","calls","loose","loose_calls","cache_hits"))
    assert len(sizes)==12 and len(reads)==48
    return sizes,reads

N,R=[parse(x) for x in sys.argv[1:]]
assert N[0]==R[0] and set(N[1])==set(R[1])
print("family cache isolated_width stock_packed/top_packed/corrected_packed stock_calls/top_calls/corrected_calls corrected_change% lane")
for lane,(sizes,reads) in zip(("ordinary","race"),(N,R)):
    for fam,warm,w,m in sorted(reads):
        if m!="stock":
            continue
        base,top,new=[reads[fam,warm,w,mode] for mode in ("stock","layout","base-layout")]
        sa,sb,sc=[sizes[fam,warm,mode] for mode in ("stock","layout","base-layout")]
        assert sa[0]==sb[0]==1 and sc[0]==0 and sa[1]==sb[1]<sc[1]
        assert all(x[2]==x[3]==0 for x in (base,top,new))
        assert top[0]==base[0]
        if warm=="false":
            assert new[0]<base[0]
        elif fam=="pythia" or w in (131072,524288):
            assert new[0]>base[0]
        print(fam,warm,w,"/".join(str(q[0]) for q in (base,top,new)),
              "/".join(str(q[1]) for q in (base,top,new)),f"{(new[0]/base[0]-1)*100:.2f}",lane)
print("family verified_cache stock/top/corrected ext4 allocated bytes")
for fam,warm,mode in sorted(N[0]):
    if mode=="stock":
        print(fam,warm,"/".join(str(N[0][fam,warm,q][1]) for q in ("stock","layout","base-layout")))
