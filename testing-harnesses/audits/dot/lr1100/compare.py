from pathlib import Path
import json,re,statistics,sys
span=json.loads(Path(sys.argv[1]).read_text())["disjoint"]
plans=[]
for bits in range(1<<(len(span)-1)):
    seg=[];start=span[0][0]
    for j,p in enumerate(span[:-1]):
        if bits>>j&1:seg.append([start,p[1]]);start=span[j+1][0]
    seg.append([start,span[-1][1]])
    plans.append(seg)
assert len(plans)==32
rate=80*(1<<20)
allrows={}
for file in sys.argv[2:]:
    text=Path(file).read_text()
    for p,d,n,ns,_ in re.findall(r"workers=(\d+) delay=(\d+)ms leaf_requests=(\d+) ns=(\d+) bytes=(\d+)",text):
        allrows.setdefault((Path(file).stem,int(p),int(d),int(n)),[]).append(int(ns)/1e6)
output=[]
for p in (1,4):
 for d in (4,25):
    def warp(s):
        time=[d+(b-a)*1000/rate for a,b in s]
        return sum(time)/p+(1-1/p)*max(time)
    b=min(plans,key=lambda s:(warp(s),sum(z-a for a,z in s),len(s)))
    row=dict(parallelism=p,delay_ms=d,modeled_choice=len(b),modeled_ms=warp(b),planned=b,observed={})
    for par in ("focus","race"):
        scores={n:statistics.median(m) for n in (1,4,6) if len(m:=allrows.get((par,p,d,n),[]))==5}
        assert len(scores)==3
        row["observed"][par]=dict(best=min(scores,key=scores.get),medians=scores)
    output.append(row)
print(json.dumps(output,indent=2))
