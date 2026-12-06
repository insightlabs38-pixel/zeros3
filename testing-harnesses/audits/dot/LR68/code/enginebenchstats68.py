import csv
from pathlib import Path
import re
from statistics import median
import sys

p=Path(sys.argv[1]); w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
cpu={}; whole={}
for f in p.glob("*.log"):
    lim,i,mode=f.stem.split("-",2)
    data=f.read_text()
    if not data.strip().endswith("\nPASS"): continue
    side=f.with_suffix(".cpu").read_text().split()
    if len(side)!=3: continue
    cpu[lim,int(i)]=(mode,sum(map(float,side[:2])))
    for l in data.splitlines():
        m=re.match(r"(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
        if m:
            key,ns,b,ops=m.groups()
            whole.setdefault((lim,mode,key),[]).append((float(ns),int(b),int(ops)))

if "--cpu" in sys.argv:
    w.writerow(("limit","pair","kind","base_cpu_s","candidate_or_A_cpu_s","cpu_ratio"))
    for lim,start in (("900MiB",0),("96MiB",10)):
        for i in range(start,start+10,2):
            a=cpu.get((lim,i));b=cpu.get((lim,i+1))
            if a is None or b is None:continue
            if a[0]=="candidate":a,b=b,a
            w.writerow((lim,(i-start)//2,"A/A" if b[0]=="stock" else "candidate/base",a[1],b[1],f"{b[1]/a[1]:.5f}"))
else:
    w.writerow(("limit","mode","case","samples","median_ns","median_alloc_B","median_allocs","ns_ratio","alloc_B_ratio","allocs_ratio"))
    for (lim,mode,key),rows in sorted(whole.items()):
        z=list(map(median,zip(*rows)))
        ref=list(map(median,zip(*whole[lim,"stock",key])))
        w.writerow((lim,mode,key,len(rows),*z,*[f"{x/y:.5f}" for x,y in zip(z,ref)]))
