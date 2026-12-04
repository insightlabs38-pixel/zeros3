#!/usr/bin/env python3
import re,sys
from pathlib import Path
from statistics import median
from collections import defaultdict
data=defaultdict(dict)
pat=re.compile(r'^(Benchmark[^\s]*?)(?:-\d+)?\s+\d+\s+([\d.]+)\s+ns/op.*?\s+([\d.]+)\s+B/op\s+([\d.]+)\s+allocs/op')
family=sys.argv[1]
base=sys.argv[2] if len(sys.argv)>2 else 'stock'
paths={}
for p in Path("raw").glob(f"pair-{family}-*.log"):
 m=re.fullmatch(rf'pair-{re.escape(family)}-(.+)-(\d+)\.log',p.name)
 if m: paths[m.groups()]=p.read_text()
for (v,i),contents in paths.items():
 for l in contents.splitlines():
  if (m:=pat.match(l)):
   k,t,b,a=m.groups(); data[k,v][i]=tuple(map(float,(t,b,a)))
print('bench\tbaseline\tvariant\tpairs\tbase_ns\tcandidate_ns\tpaired_pct\tfaster_pairs\tbase_B\tcandidate_B\tbase_allocs\tcandidate_allocs')
for (k,v),z in sorted(list(data.items())):
 for ref in ([base] if v!=base else []):
  x=data[k,ref];keys=x.keys()&z.keys()
  if keys:
   med=lambda q,i:median(q[j][i] for j in keys)
   print(k,ref,v,len(keys),med(x,0),med(z,0),round(100*(median(z[j][0]/x[j][0] for j in keys)-1),2),sum(z[j][0]<x[j][0] for j in keys),med(x,1),med(z,1),med(x,2),med(z,2),sep='\t')
