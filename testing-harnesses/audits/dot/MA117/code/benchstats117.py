"""Median repeated MA117 runs; CPU pairs keep user and system separate."""
import argparse,csv,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median

p=argparse.ArgumentParser()
p.add_argument("timing",type=Path)
p.add_argument("lane",choices=["group","native","ablation","cpu"])
a=p.parse_args()
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
if a.lane=="cpu":
    runs={}
    for f in a.timing.glob("native-*.cpu"):
        _,n,m=f.stem.split("-")
        s=f.read_text().split()
        if len(s)==3:runs[int(n)]=(m,*map(float,s))
    w.writerow(("pair","kind","base_user_s","selected_user_s","user_ratio","base_sys_s","selected_sys_s","sum_cpu_ratio"))
    for i in range(0,10,2):
        x,y=runs.get(i),runs.get(i+1)
        if x is None or y is None:continue
        if x[0]=="selected":x,y=y,x
        w.writerow((i//2,"A/A" if y[0]=="stock" else "candidate/base",x[1],y[1],f"{y[1]/x[1]:.6f}",x[2],y[2],f"{(y[1]+y[2])/(x[1]+x[2]):.6f}"))
else:
    rows=defaultdict(list)
    for f in a.timing.glob(a.lane+"-*.log"):
        data=f.read_text()
        if not data.rstrip().endswith("\nPASS"):continue
        for l in data.splitlines():
            m=re.match(r"(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
            if not m:continue
            k,ns,b,n=m.groups()
            if a.lane=="group":
                k,v=k.rsplit("/",1)
            else:
                v=f.stem.split("-",2)[2]
            rows[k,v].append((float(ns),int(b),int(n)))
    if a.lane=="ablation":
        for f in a.timing.glob("native-*-stock.log"):
            for l in f.read_text().splitlines():
                m=re.match(r"(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
                if m:
                    k,ns,b,n=m.groups()
                    rows[k,"stock"].append((float(ns),int(b),int(n)))
    w.writerow(("case","variant","samples","median_ns","median_B","median_objects","ns_ratio","B_ratio","object_ratio"))
    for (k,v),q in sorted(rows.items()):
        med=list(map(median,zip(*q)))
        ref=rows.get((k,"stock"))
        ratios=[f"{x/y:.6f}" if y else "n/a" for x,y in zip(med,map(median,zip(*ref)))] if ref else ["n/a"]*3
        w.writerow((k,v,len(q),*med,*ratios))
