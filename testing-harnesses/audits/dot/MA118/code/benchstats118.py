"""Summarize exact heap controls, whole codec and paired process CPU."""
import argparse, csv, re, sys
from pathlib import Path
from collections import defaultdict
from statistics import median

p=argparse.ArgumentParser()
p.add_argument("root",type=Path)
p.add_argument("lane",choices=["native","ablation","cpu"])
a=p.parse_args()
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
if a.lane=="cpu":
    r={}
    for f in a.root.glob("native-*.cpu"):
        _,i,k=f.stem.split("-")
        q=f.read_text().split()
        if len(q)==3:r[int(i)]=(k,*map(float,q))
    w.writerow(("pair","kind","base_user","candidate_user","user_ratio","base_sys","candidate_sys","cpu_ratio"))
    for i in range(0,10,2):
        if i not in r or i+1 not in r:continue
        x,y=r[i],r[i+1]
        if x[0]=="combo": x,y=y,x
        w.writerow((i//2,"A/A" if y[0]=="stock" else "candidate/base",
                    x[1],y[1],y[1]/x[1],x[2],y[2],(y[1]+y[2])/(x[1]+x[2])))
else:
    rs=defaultdict(list)
    for f in a.root.glob("*.log"):
        if not (f.name.startswith(a.lane+"-") or a.lane=="ablation" and f.name.startswith("native-") and f.stem.endswith("-stock")):continue
        txt=f.read_text().strip()
        if not txt.endswith("\nPASS"):continue
        v=f.stem.split("-",2)[2]
        for l in txt.splitlines():
            m=re.match(r"(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
            if m:
                key,n,b,ob=m.groups()
                rs[key,v].append((float(n),int(b),int(ob)))
    w.writerow(("case","variant","samples","median_ns","median_B","median_allocs","ns_ratio","B_ratio","allocs_ratio"))
    for (k,v),r in sorted(rs.items()):
        q=list(map(median,zip(*r)))
        base=rs.get((k,"stock"))
        w.writerow((k,v,len(r),*q,*[f"{x/y:.6f}" if y else "NA" for x,y in zip(q,map(median,zip(*base)))])) if base else None
