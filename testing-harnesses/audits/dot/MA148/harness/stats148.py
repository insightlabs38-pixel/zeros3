#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
d=defaultdict(dict);names=[]
for arg in sys.argv[1:]:
    name,file=arg.split("=",1);names.append(name)
    cohort=0
    for l in Path(file).read_text().splitlines():
        x=l.split("\t")
        if x[0]=="PAIR":cohort=int(x[1])
        if x[0]=="PLAN148":
            _,kind,i,n,b,a,t=x;d["plan",kind,cohort,i][name]=int(n),int(b),int(a),int(t)
        if x[0]=="NATIVE147":
            _,w,k,m,i,n,b,t=x;d["proof",w+"/"+k+"/"+m,cohort,i][name]=int(n),int(b),0,int(t)
print("stage lane mode pairs records_or_calls median_allocB median_allocs median_wall_paired_ratio".replace(" ","\t"))
for a,b in sorted({k[:2] for k in d}):
 q=[x for k,x in d.items() if k[:2]==(a,b)]
 if not all(set(x)==set(names) for x in q): raise ValueError("incomplete report "+a+"/"+b)
 assert len({x[n][0] for x in q for n in names})==1
 for n in names:
  print(a,b,n,len(q),q[0][n][0],median(x[n][1] for x in q),median(x[n][2] for x in q),round(median(x[n][3]/x[names[0]][3] for x in q),3),sep="\t")
