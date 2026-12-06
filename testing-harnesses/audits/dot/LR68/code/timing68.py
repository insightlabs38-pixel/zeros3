"""Summarize LR68 native replay, resident process and synthetic scale runs."""
import argparse,csv,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median

p=argparse.ArgumentParser()
p.add_argument("root",type=Path)
p.add_argument("type",choices=["trace","rss","scale"])
a=p.parse_args()
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")

def rfloat(l):
    return "n/a" if l is None else f"{l:.4f}"

if a.type=="rss":
    out=defaultdict(list)
    for f in a.root.glob("rss-*.log"):
        s=f.read_text()
        if not s.rstrip().endswith("\nPASS"):continue
        line=next(x for x in s.splitlines() if ": resident68" in x).split(": resident68",1)[1].strip().split("\t")
        v=line[0]
        *counts,time=map(int,line[1:8])
        hw,rss=map(int,re.findall(r"(\d+) kB",line[9]))
        _,rss0=map(int,re.findall(r"(\d+) kB",line[8]))
        out[v].append((*counts,time,hw,rss,rss-rss0))
    w.writerow(("lane","samples","directories","classes","arrays_B","delta_HeapAlloc_B","build_TotalAlloc_B","build_mallocs","build_ns","HWM_kB","steady_RSS_kB","delta_RSS_kB"))
    for v,r in sorted(out.items()):
        w.writerow((v,len(r),*map(median,zip(*r))))
else:
    out=defaultdict(list)
    for f in a.root.glob(a.type+"-*.log"):
        buf=f.read_text()
        if not buf.rstrip().endswith("\nPASS"):continue
        for line in buf.splitlines():
            m=re.match(r"Benchmark\S+/(\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
            if not m:continue
            path,ns,by,nob=m.groups()
            # Name retains the corpus or scale, operation (if present) and lane.
            fields=line.split()[0].split("/")
            group="/".join(fields[1:-1])
            mode=fields[-1]
            out[group,mode].append((float(ns),int(by),int(nob)))
    w.writerow(("group","lane","samples","median_ns","median_B","median_allocs","ns_vs_stock"))
    for (group,mode),r in sorted(out.items()):
        ns,b,nob=map(median,zip(*r))
        base=out.get((group,"stock"))
        ratio=ns/median(x[0] for x in base) if base else None
        w.writerow((group,mode,len(r),ns,b,nob,rfloat(ratio)))
