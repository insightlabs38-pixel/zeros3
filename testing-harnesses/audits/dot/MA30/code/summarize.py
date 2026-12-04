#!/usr/bin/env python3
import re,sys
from statistics import median
from pathlib import Path
from collections import defaultdict
data=defaultdict(dict)
pat=re.compile(r'^(Benchmark[^\s]*?)(?:-\d+)?\s+\d+\s+([\d.]+)\s+ns/op.*?\s+([\d.]+)\s+B/op\s+([\d.]+)\s+allocs/op')
family=sys.argv[1] if len(sys.argv)>1 else 'native'
for p in Path('raw').glob(f'{family}-*-*.log'):
 m=re.fullmatch(rf'{family}-(.*)-(\d+)\.log',p.name)
 if not m:continue
 v,n=m.groups()
 for l in p.read_text().splitlines():
  m=pat.match(l)
  if not m:continue
  name,ns,b,a=m.groups()
  data[(name,v)][int(n)]=tuple(map(float,(ns,b,a)))
print('benchmark\tcomparison_base\tvariant\tpairs\tbase_ns\tvariant_ns\tpaired_pct\twin_pairs\tbase_B\tvariant_B\tbase_allocs\tvariant_allocs')
for (n,v),d in sorted(data.items()):
 comps={'initial':['stock','without-nav'],'without-nav':['stock'],'borrow':['stock','initial'],'selective':['stock','initial','borrow'],'sqlite-only':['stock','selective']}.get(v,[])
 for av in comps:
  a=data[(n,av)];ks=a.keys()&d.keys()
  if not ks:continue
  med=lambda x,j:median(x[k][j] for k in ks)
  print(n,av,v,len(ks),med(a,0),med(d,0),round(100*(median(d[k][0]/a[k][0] for k in ks)-1),2),sum(d[k][0]<a[k][0] for k in ks),med(a,1),med(d,1),med(a,2),med(d,2),sep='\t')
