#!/usr/bin/env python3
"""Read native ext4 trace and model cap/placement vs survivor footprint."""
from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
def round4(x): return (x+4095)//4096*4096
def batches(keys,d,maxbytes):
    group=[]; size=0
    for k in keys:
        n=d[k][0]
        if group and size+n>maxbytes:
            yield group
            size=0;group=[]
        group.append(k);size+=n
    if group: yield group
def charge(keys,d):
    return round4(sum(d[k][0] for k in keys))+round4(48+44*len(keys))
def trace(path):
    d=defaultdict(dict); refs=defaultdict(lambda:defaultdict(list)); dirs={}
    for line in Path(path).read_text().splitlines():
        z=line.split()
        if z and z[0]=="LR117PAGE":
            _,s,v,h,n,b,level=z
            refs[s][int(v)].append(h)
            row=(int(n),int(b),int(level))
            assert h not in d[s] or d[s][h]==row
            d[s][h]=row
        elif z and z[0]=="LR117DIR":
            dirs[z[1]]=int(z[2])
    return d,refs,dirs
d,refs,dirs=trace(sys.argv[1])
print("shape\torder\tcap\tretained\tloose_data_blocks\tpacked_data_index_blocks\tleftover_raw_B\tpack_count")
for s,ages in refs.items():
    first={};last={}
    for age,visit in sorted(ages.items()):
        for ordinal,k in enumerate(visit):
            first.setdefault(k,(age,ordinal))
            last[k]=(age,ordinal)
    for ordering,u in [('hash',sorted(first)),('birth',sorted(first,key=first.get)),('expiry_oracle',sorted(first,key=last.get))]:
        for cap in (64<<10,256<<10,1<<20,64<<20):
            all_groups=list(batches(u,d[s],cap))
            for keep in (1,3,6,12):
                live={k for age in sorted(ages)[-keep:] for k in ages[age]}
                retained=[g for g in all_groups if any(k in live for k in g)]
                loose=sum(d[s][k][1] for k in live)
                cost=sum(charge(g,d[s]) for g in retained)
                dead=sum(d[s][k][0] for g in retained for k in g if k not in live)
                print(s,ordering,cap,keep,loose,cost,dead,len(retained),sep="\t")
