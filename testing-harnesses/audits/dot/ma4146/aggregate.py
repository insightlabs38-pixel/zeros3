from pathlib import Path
from statistics import median
import json,re,sys
here=Path(__file__).resolve().parent
pattern=re.compile(r"MA4146 frame file=(\S+) explicit=(\w+) round=(\d+) arm=(\d+) frames=(\d+) model=(\d+) multi=(\d+) alloc=(\d+) calls=(\d+) ns=(\d+)")
def read(phase,repeats):
    log=(here/"raw"/(phase+".log")).read_text()
    assert log.count("MA4146 exact:")==10
    data={}
    for f,e,r,a,*n in pattern.findall(log):
        rows=data.setdefault((f,e=="true"),{})
        assert (int(r),int(a)) not in rows
        rows[int(r),int(a)]=tuple(map(int,n))
    assert len(data)==14
    for k,x in data.items():
        assert set(x)=={(r,a) for r in range(repeats) for a in (0,7,8,15,16,23,32,39)}
        assert len({z[:3] for z in x.values()})==1
    return data
x,y=read("focus",2),read("race",1)
assert set(x)==set(y)
summary=[]
for k,group in sorted(x.items()):
    assert group[0,0][:3]==y[k][0,0][:3]
    z=[]
    for a in (0,7,8,15,16,23,32,39):
        rows=[group[i,a] for i in range(2)]
        z.append(dict(arm=a,allocation_bytes=median(t[3] for t in rows),calls=median(t[4] for t in rows),
                      ns=median(t[5] for t in rows),wins=sum(t[5]<group[i,0][5] for i,t in enumerate(rows))))
    f,m,u=group[0,0][:3]
    summary.append(dict(file=k[0],explicit=k[1],frames=f,modeled_blocks=m,multiblock_frames=u,arms=z))
json.dump(summary,sys.stdout,indent=2)
print()
