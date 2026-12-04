#!/usr/bin/env python3
from pathlib import Path
from collections import defaultdict
from statistics import median
import re,sys
fams=sys.argv[1:] or ['lab','isolated','root','native']
for fam in fams:
 groups=defaultdict(lambda:defaultdict(dict))
 for path in sorted(Path('raw').glob(f'{fam}-*.log')):
  m=re.fullmatch(rf'{fam}-(.+)-(\d+)\.log',path.name)
  if m is None: continue
  variant,i=m.groups()
  for line in path.read_text().splitlines():
   m=re.match(r'(Benchmark\S+?)\s+\d+\s+([0-9.]+)\s+ns/op\b(.*)',line)
   if not m: continue
   key,ns,tail=m.groups()
   key=re.sub(r'-\d+$','',key)
   def metric(name):
    x=re.search(rf'([0-9.]+)\s+{name}\b',tail)
    return float(x[1]) if x else 0
   groups[key][variant][i]=(float(ns),metric('B/op'),metric('allocs/op'),metric('queue-slots'))
 print('family\tbenchmark\tvariant\tpairs\tbase_ns\tvariant_ns\tpaired_pct\twin_pairs\tbase_B\tvariant_B\tbase_allocs\tvariant_allocs\tbase_queue\tvariant_queue')
 for key,variants in sorted(groups.items()):
  a=variants.get('stock',{})
  for name,b in sorted(variants.items()):
   if name=='stock': continue
   keys=a.keys()&b.keys()
   if not keys: continue
   x,y=[a[i] for i in keys],[b[i] for i in keys]
   med=lambda z,i:median(g[i] for g in z)
   vals=[fam,key,name,len(keys),med(x,0),med(y,0),round(100*(median(b[i][0]/a[i][0] for i in keys)-1),2),sum(b[i][0]<a[i][0] for i in keys)]
   vals.extend(k for i in (1,2,3) for k in (med(x,i),med(y,i)))
   print(*vals,sep='\t')
