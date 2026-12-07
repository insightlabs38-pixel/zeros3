#!/usr/bin/env python3
"""Descriptive, not population inference. Loads only matched completed cells."""
from collections import defaultdict
import csv
from pathlib import Path
from statistics import median
import hashlib
import sys

def load(p):
    return list(csv.DictReader(p.open(),delimiter="\t"))

def parallel(rows):
    for label,r in enumerate(rows):
        p=tuple(float(r[k]) for k in ("nativePair0","nativePair1"))
        q=tuple(float(r[k]) for k in ("aliasPair0","aliasPair1"))
        yield r["metric"],p,q

def by_variant(rows):
    cols=("file","bytes","contains_modeled","metric")
    by={}
    for r in rows:
        k=tuple(r[x] for x in cols)
        by.setdefault(k,{})[r["variant"]]=tuple(float(r[x]) for x in ("paired1_ratio","paired2_ratio"))
    for k,a in by.items():
        yield k[-1],a["native"],a["alias"]

path=Path(sys.argv[1])
fields=["batch","sha256","cpuCells","cpuPairs","pairAbsPctMedian","pairAbsPctP95","pairAbsPctMax","pairAliasBetter5","pairAliasBetter10","pairAliasBetter20","pairAliasWorse10","cellBothAliasBetter10","cellBothAliasWorse10","controlAliasPair0Median","controlAliasPair1Median","stableCandidateBelowBothAliases","allocAliasMaxAbsPct"]
print(*fields,sep="\t")
for name,f in [("MA515","ma515/raw/summary.tsv"),("MA517","ma517/raw/summary.tsv"),("MA518","ma518/raw/summary.tsv"),("MA519","ma519/raw/summary.tsv"),("MA522","ma522/raw/summary.tsv")]:
    p=path/f
    rows=load(p)
    data=list(by_variant(rows) if name=="MA519" else parallel(rows))
    cp=[(a,b) for k,a,b in data if k in ("cpu_ns","cpu_ns_op")]
    ap=[b for k,_,b in data if k in ("alloc_B","alloc_B_op")]
    b=[x for _,a in cp for x in a]
    ab=sorted(abs(x-1)*100 for x in b)
    print(name,hashlib.sha256(p.read_bytes()).hexdigest(),len(cp),len(b),f"{median(ab):.4f}",f"{ab[(95*len(ab)+99)//100-1]:.4f}",f"{max(ab):.4f}",
          sum(x<.95 for x in b),sum(x<.90 for x in b),sum(x<.80 for x in b),sum(x>1.10 for x in b),
          sum(all(x<.90 for x in a) for _,a in cp),sum(all(x>1.10 for x in a) for _,a in cp),
          *(round(median(a[i] for _,a in cp),6) for i in (0,1)),
          sum(all(p[i]<q[i] and p[i]<.95 for i in range(2)) for p,q in cp),
          f"{max(abs(1-x)*100 for y in ap for x in y):.4f}",sep="\t")
