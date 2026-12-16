#!/usr/bin/env python3
"""Five-axis nondominance on recorded archive traffic, never a latency model."""
from pathlib import Path
import sys

def load(path):
    states,rows={},[]
    for l in Path(path).read_text().splitlines():
        if "MA4250 family=" in l:
            d=dict(w.split("=",1) for w in l.split("MA4250 ",1)[1].split())
            k=d["family"],d["mode"]
            assert k not in states
            states[k]=int(d["alloc"])
        if "MA4250 sweep " in l:
            rows.append(dict(w.split("=",1) for w in l.split("MA4250 sweep ",1)[1].split()))
    assert len(states)==4 and len(rows) in (224,96)
    panels={}
    for d in rows:
        k=d["family"],d["competition"],int(d["round"])
        name=d["mode"],int(d["mib"])
        v=(int(d["mib"])*(1<<20),int(d["retained"]),states[d["family"],d["mode"]],
           int(d["packed"]),int(d["calls"]))
        assert int(d["loose"])==int(d["loose_calls"])==0 and v[1]<=v[0]
        panel=panels.setdefault(k,{})
        assert name not in panel
        panel[name]=v
    return panels

def dominates(a,b):
    return all(x<=y for x,y in zip(a,b)) and any(x<y for x,y in zip(a,b))

for lane,path in zip(("ordinary","race"),sys.argv[1:]):
    panels=load(path)
    last=max(k[2] for k in panels)
    print(lane,"family pressure pass surviving guard(capMiB, observed-retained-B, ext4-B, archive-stored-B, archive-calls)")
    for k,table in sorted(panels.items()):
        if k[2] not in (0,last):
            continue
        keep=[]
        for (form,mib),item in sorted(table.items()):
            if not any(dominates(q,item) for q in table.values()):
                keep.append(form+str((mib,*item[1:])).replace(" ",""))
        zero=[f"{form}:{mib}" for (form,mib),v in sorted(table.items()) if v[-2:]==(0,0)]
        print(*k," ".join(keep),"zero_candidates="+(",".join(zero) if zero else "none"))
