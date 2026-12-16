#!/usr/bin/env python3
from pathlib import Path
import sys

def read(path,mibs,rounds):
    out={}
    for line in Path(path).read_text().splitlines():
        if "MA4250 sweep " not in line:
            continue
        r=dict(k.split("=",1) for k in line.split("MA4250 sweep ",1)[1].split())
        k=r["family"],r["mode"],int(r["mib"]),r["competition"],int(r["round"])
        assert k not in out
        v=tuple(int(r[f]) for f in ("packed","calls","loose","loose_calls","hits","admits","evictions","retained","entries"))
        assert v[2:4]==(0,0) and v[7]<=int(r["mib"])*(1<<20)
        out[k]=v
    assert set(out)=={(f,m,b,c,r) for f in ("pythia","olmo") for m in ("stock","base-layout")
                      for b in mibs for c in ("false","true") for r in range(rounds)}
    return out

n=read(sys.argv[1],[0,1,2,4,8,16,32],4)
r=read(sys.argv[2],[0,2,8,32],3)
print("lane family budget_MiB competition round first:last stock_B corrected_B stock_calls corrected_calls stock_hits corrected_hits stock_retained corrected_retained")
for name,table,last in (("ordinary",n,3),("race",r,2)):
    for f,m,b,c,q in sorted(table):
        if m!="stock" or q not in (0,last):
            continue
        a,z=table[f,"stock",b,c,q],table[f,"base-layout",b,c,q]
        print(name,f,b,c,q,a[0],z[0],a[1],z[1],a[4],z[4],a[7],z[7])
print("equivalent_common_rows",sum(n[k]==v for k,v in r.items()),"of",len(r))
