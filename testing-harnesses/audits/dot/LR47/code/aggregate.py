#!/usr/bin/env python3
"""Aggregate fully emitted archive sizes and classify separately priced gates."""
from collections import defaultdict
from pathlib import Path
import re
import sys

def rows(path, line_type):
    if not path.exists(): return
    pat=r"(\w+)=(\[[^]]*\]|[^\s]+)"
    for line in path.read_text().splitlines():
        if line.startswith(line_type+" "):
            yield dict(re.findall(pat,line))

root=Path(sys.argv[1])
print("type\tpart\tfamily\tcohort\trole\twin\tstock\tstock_struct\tknown_identity\toracle\toracle_mode\toverall_saved\tbest_struct\tstruct_mode\tstruct_saved")
for part in ["fit","heldout","validation","large"]:
    panels=defaultdict(dict)
    for p in rows(root/f"portfolio-{part}.txt","lr47-archive"):
        key=(p["family"],p["cohort"],p["role"],p["win"])
        panels[key][p["mode"]]=p
    group=defaultdict(lambda:[0,0,0,0,0,0])
    for (f,c,r,w), x in sorted(panels.items()):
        def val(k):return int(x[k]["bytes"])
        stock,s1,idn=map(val,["stock-no-structure","stock-structure","identity"])
        k0=min(x,key=lambda k:(val(k), k not in {"stock-no-structure","identity","direct"}, k))
        ids=[k for k in x if k.startswith("rank") or k.startswith("affine")]
        k1=min(ids,key=val)
        best=min(idn,val(k1))
        print("archive",part,f,c,r,w,stock,s1,idn,val(k0),k0,stock-val(k0),val(k1),k1,idn-best,sep="\t")
        if not c.startswith("control"):
            a=group[f]
            a[0]+=1; a[1]+=stock; a[2]+=s1; a[3]+=val(k0); a[4]+=idn; a[5]+=best
    for f,v in group.items():
        print("family-total",part,f,*v,sep="\t")
print("type\tpart\tfamily\tmode\tcells\tadmitted\tprofitable\tgood_admitted\tfalse_admitted\tmissed\tpositive_net\tadmitted_net")
for stage in ["screen-fit","screen-validation","robust-validation","robust-large"]:
    p=root/f"{stage}.txt"
    for k in ["admitted","robust"]:
        by=defaultdict(lambda:[0]*7)
        for row in rows(p,"lr47-screen"):
            if k not in row:continue
            a=by[(row["family"],row["mode"])]
            delta=int(row["gain"])
            ok=delta>=max(256,int(row["baseline"])//100)
            picked=row[k]=="true"
            a[0]+=1; a[1]+=picked; a[2]+=ok; a[3]+=picked and ok
            a[4]+=picked and not ok; a[5]+=ok and not picked
            a[6]+=delta if picked else 0
        for (f,m),x in sorted(by.items()):
            print(k,stage,f,m,*x,sep="\t")
