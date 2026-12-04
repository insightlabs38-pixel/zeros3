#!/usr/bin/env python3
import re,sys
from pathlib import Path
from statistics import median
from collections import defaultdict
data=defaultdict(dict)
pat=re.compile(r'^(Benchmark[^\s]*?)(?:-\d+)?\s+\d+\s+([\d.]+)\s+ns/op.*?\s+([\d.]+)\s+B/op\s+([\d.]+)\s+allocs/op')
family=sys.argv[1] if len(sys.argv)>1 else 'native'
paths={}
if family=='lab':
 for m in re.finditer(r'^# lab-(stock|sized|reuse|reuse2)-([1-5])\.log\s*$\n([\s\S]*?)(?=^# lab-|\Z)',Path('lab.log').read_text(),re.M):
  paths[(m[1],m[2])]=m[3]
else:
 for p in Path('raw').glob(f'{family}-*-*.log'):
  m=re.fullmatch(rf'{family}-(stock|sized|reuse|reuse2)-(\d+)\.log',p.name)
  if m:paths[m.groups()]=p.read_text()
for (v,i),contents in paths.items():
 for l in contents.splitlines():
  if (m:=pat.match(l)):
   k,t,b,a=m.groups(); data[k,v][i]=tuple(map(float,(t,b,a)))
print('bench\tbaseline\tvariant\tpairs\tbase_ns\tcandidate_ns\tpaired_pct\tfaster_pairs\tbase_B\tcandidate_B\tbase_allocs\tcandidate_allocs')
for (k,v),z in sorted(list(data.items())):
 for ref in (['stock','sized'] if v in ('reuse','reuse2') else ['stock'] if v=='sized' else []):
  x=data[k,ref];keys=x.keys()&z.keys()
  if keys:
   med=lambda q,i:median(q[j][i] for j in keys)
   print(k,ref,v,len(keys),med(x,0),med(z,0),round(100*(median(z[j][0]/x[j][0] for j in keys)-1),2),sum(z[j][0]<x[j][0] for j in keys),med(x,1),med(z,1),med(x,2),med(z,2),sep='\t')
