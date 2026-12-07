#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,re
p=Path(sys.argv[1])
d={}
ident={}
for arm in ('base','native','alias'):
 data=defaultdict(lambda:defaultdict(list)); ids=defaultdict(dict);h=0
 for s in (p/f'{arm}.bench.log').read_text().splitlines():
  if s=='PASS':h+=1
  if 'MA558 family=' not in s:continue
  m=dict(re.findall(r'(\w+)=(\S+)',s));c=m['family'],m['k']
  if 'order' in m:
   assert c not in ids[h]
   ids[h][c]=[m['targets'],m['nodes'],m['order']]
   continue
  rows=data[h][c]
  assert len(rows)==int(m['cycle']) and int(m['n'])==7*int(ids[h][c][0])
  rows.append(m)
 assert h==2 and data[0].keys()==data[1].keys() and len(data[0])==len(ids[0])==3 and ids[0]==ids[1]
 assert all(len(q)==6 for r in data.values() for q in r.values())
 d[arm]=data; ident[arm]=ids
assert ident['base']==ident['alias']==ident['native']
print('family\tK\ttargets\tmetric\tbase\tnative\tnativeP0\tnativeP1\taliasP0\taliasP1')
for c in sorted(d['base'][0]):
 for key in ('cpuNS','wallNS','allocB','allocs'):
  row=[[median(int(m[key]) for m in a[i][c]) for i in range(2)] for a in d.values()]
  mice=[round(x/row[0][i],6) if row[0][i] else 'NA' for arm in row[1:] for i,x in enumerate(arm)]
  print(*c,ident['base'][0][c][0],key,median(row[0]),median(row[1]),*mice,sep='\t')
