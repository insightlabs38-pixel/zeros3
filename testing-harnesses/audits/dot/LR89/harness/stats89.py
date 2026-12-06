#!/usr/bin/env python3
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
v=defaultdict(dict); shapes={}
root=Path(sys.argv[1])
for l in (root/"raw/alternate-paired.log").read_text().splitlines():
 if l.startswith("ALT89\t"):
  _,name,i,m,t,alloc,cap=l.split("\t");v[name,int(i)][int(m)]=int(t),int(alloc),int(cap)
for l in (root/"raw/native-metadata.txt").read_text().splitlines()[1:]:
 f,n,use,old,new,sha=l.split();shapes[f]=(int(old),int(new),int(use))
print("family pairs old_ns direct_ns column_ns direct_paired_ratio column_paired_ratio direct_extra_us bytes_saved bandwidth_point_MBps")
for f in sorted({x[0] for x in v}):
 q=[values for k,values in v.items() if k[0]==f and len(values)==3]
 assert len(q)==12
 med=[median(x[i][0] for x in q)/24 for i in range(3)]
 dr=median(x[1][0]/x[0][0] for x in q);cr=median(x[2][0]/x[0][0] for x in q)
 extra=median((x[1][0]-x[0][0])/24/1000 for x in q)
 a,b,n=shapes[f]
 cutoff=(a-b)/extra if extra>0 and n else 0.0 # bytes/us = decimal MB/s
 print(f,len(q),*(round(x,1) for x in med),round(dr,3),round(cr,3),round(extra,2),a-b,round(cutoff,2),sep="\t")
