#!/usr/bin/env python3
import collections
import re
import sys

p=re.compile(r'\bLR275 v=(\d+) path=("(?:[^"\\]|\\.)*") sha=([a-f0-9]{64}) size=(\d+) direct=(\d+) stock=(\d+) samePath=(\d+) oneSlot=(\d+) oldFirst=(\d+) rows=(\d+) prior=(\d+) intra=(\d+) exact=(\d+)')
family=None
seen=set()
by=collections.defaultdict(list)
for line in open(sys.argv[1]):
    m=re.match(r"=== RUN +TestLR275HistoryRank/(curl|lua)\s*$",line)
    if m:family=m[1]
    if 'LR275 v=' not in line:continue
    m=p.search(line)
    assert m and family,line
    rev,path,sha,*body=m.groups()
    cols=tuple(map(int,body))
    key=family,rev,path
    assert key not in seen and all(0<n<=cols[1] for n in cols[2:6]),line
    seen.add(key)
    by[family,rev].append(cols)
    by[family,"all"].append(cols)
assert set(by)=={(f,v) for f in ('curl','lua') for v in ('2','3','all')}, list(by)
print("family\trevision\tmethod\ttargets\texactPairPrograms\tstockSlotsOlder\tstockSlotsSameRelease\tdirectB\tstockB\ttrialB\twins\tties\tlosses\tmaxLossB\tchangePct")
for (fam,ver), rs in sorted(by.items()):
    orig=sum(x[2] for x in rs)
    for i,name in enumerate(("samePath","oneSlot","oldFirst"),3):
        new=sum(x[i] for x in rs)
        wins=sum(x[i]<x[2] for x in rs)
        losses=sum(x[i]>x[2] for x in rs)
        print(fam,ver,name,len(rs),sum(x[9] for x in rs),sum(x[7] for x in rs),sum(x[8] for x in rs),sum(x[1] for x in rs),orig,new,wins,len(rs)-wins-losses,losses,max([0]+[x[i]-x[2] for x in rs]),f"{100*(new/orig-1):.4f}",sep="\t")
