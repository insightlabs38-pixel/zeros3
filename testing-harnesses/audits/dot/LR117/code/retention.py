#!/usr/bin/env python3
"""Immutable placement decided after version 7; later native pages are appended."""
from pathlib import Path
from collections import defaultdict
import sys
if len(sys.argv)!=2: raise SystemExit("usage: retention.py footprint-ext.log")
refs=defaultdict(lambda:defaultdict(list));metrics=defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
    p=line.split()
    if p and p[0]=="LR117PAGE":
        _,s,v,h,n,b,lv=p
        refs[s][int(v)].append(h);metrics[s][h]=(int(n),int(b))
def r4(x): return (x+4095)//4096*4096
def pack(entries,m,cap):
    g=[]; size=0
    for k in entries:
        n=m[k][0]
        if g and size+n>cap:
            yield g; g=[];size=0
        g.append(k);size+=n
    if g:yield g
def footprint(g,m):return r4(sum(m[k][0] for k in g))+r4(48+44*len(g))
print("shape\tmode\tcap\tkeep\tloose\tpacked\tdead_bytes\tretained_groups")
for shape,a in refs.items():
    m=metrics[shape]
    early=list(dict.fromkeys(x for i in range(8) for x in a[i]))
    early_set=set(early)
    late=list(dict.fromkeys(x for i in range(8,12) for x in a[i] if x not in early_set))
    live_anchor=set(a[7])
    for cap in (64<<10,256<<10,1<<20):
        for mode in ("birth","anchor"):
            if mode=="birth": base=list(pack(early,m,cap))
            else: base=list(pack((k for k in early if k in live_anchor),m,cap))+list(pack((k for k in early if k not in live_anchor),m,cap))
            base+=list(pack(late,m,cap))
            for k in (1,3,6,12):
                live={x for i in range(12-k,12) for x in a[i]}
                g=[p for p in base if any(x in live for x in p)]
                loose=sum(m[x][1] for x in live)
                print(shape,mode,cap,k,loose,sum(footprint(p,m) for p in g),sum(m[x][0] for p in g for x in p if x not in live),len(g),sep="\t")
