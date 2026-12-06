"""Repeated fixed-core benchmark and process CPU receipts."""
import argparse
from collections import defaultdict
import csv
from pathlib import Path
import re
from statistics import median
import sys

p=argparse.ArgumentParser()
p.add_argument("directory",type=Path)
p.add_argument("phase",choices=["stage","native","cpu"])
a=p.parse_args()
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")

if a.phase=="cpu":
    cpu={}
    for f in a.directory.glob("native-*.cpu"):
        _,i,v=f.stem.split("-",2)
        xs=f.read_text().split()
        if len(xs)!=3: continue
        cpu[int(i)]=(v,sum(float(x) for x in xs[:2]))
    w.writerow(("pair","kind","base_process_cpu_s","compared_process_cpu_s","ratio"))
    for i in range(0,12,2):
        if i not in cpu or i+1 not in cpu: continue
        left,right=cpu[i],cpu[i+1]
        if left[0]=="final-qual": left,right=right,left
        w.writerow((i//2,"A/A" if right[0]=="base-native" else "candidate/base",
                    f"{left[1]:.3f}",f"{right[1]:.3f}",f"{right[1]/left[1]:.4f}"))
    raise SystemExit
data=defaultdict(list)
for f in a.directory.glob(a.phase+"-*.log"):
    _,i,v=f.stem.split("-",2)
    txt=f.read_text()
    if not txt.rstrip().endswith("\nPASS"): continue
    for l in txt.splitlines():
        m=re.match(r"(Benchmark\S+)\s+\d+\s+(\d+(?:\.\d+)?) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
        if m:
            name,ns,b,objs=m.groups()
            data[(v,name)].append((float(ns),int(b),int(objs)))
baseline="base" if a.phase=="stage" else "base-native"
w.writerow(("variant","case","samples","median_ns","median_B","median_objects","ns_ratio","B_ratio","object_ratio"))
for (v,name),rows in sorted(data.items()):
    bs=data.get((baseline,name))
    if bs is None:continue
    vals=list(map(median,zip(*rows)))
    ctr=list(map(median,zip(*bs)))
    w.writerow([v,name,len(rows),*vals,*[f"{n/d:.4f}" if d else "n/a" for n,d in zip(vals,ctr)]])
