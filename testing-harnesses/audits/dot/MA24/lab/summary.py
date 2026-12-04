from pathlib import Path
from statistics import median
from collections import defaultdict
import re
import csv
import sys
r=defaultdict(list)
for p in Path('logs').glob('*.bench'):
 lines=p.read_text().splitlines()
 assert 'PASS' in lines,p
 arm=p.name.split('.')[0]
 for s in lines:
  if not s.startswith('Benchmark'):continue
  name,count,t,_,space,_,alloc,_=s.split()
  name=re.sub(r'-\d+$','',name)
  r[arm,name].append((float(t),float(space),float(alloc)))
o=csv.writer(sys.stdout,lineterminator='\n',delimiter='\t')
o.writerow(['arm','bench','reps','ns/op','bytes/op','allocs/op','ns_delta_pct','bytes_delta_pct','alloc_delta_pct'])
for (arm,name),values in sorted(r.items()):
 ref='native-stock' if arm.startswith('native-') else 'stock'
 if (ref,name) not in r:continue
 b=tuple(map(median,zip(*r[ref,name])))
 a=tuple(map(median,zip(*values)))
 p=['NA' if y==0 else round(100*(x/y-1),2) for x,y in zip(a,b)]
 o.writerow([arm,name,len(values),*a,*p])
