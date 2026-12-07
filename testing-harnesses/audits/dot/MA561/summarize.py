#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,re
p=Path(sys.argv[1])
d={}
ident={}
for arm in ('base','native','alias'):
 data=defaultdict(lambda:defaultdict(list))
 ids=defaultdict(dict)
 h=0
 for s in (p/f'{arm}.bench.log').read_text().splitlines():
  if s=='PASS':h+=1
  if 'MA561 cell=' not in s:continue
  m=dict(re.findall(r'(\w+)=(\S+)',s))
  if 'cycle' not in m:
   assert m['cell'] not in ids[h]
   ids[h][m['cell']]=[m['manifests'],m['snapshots'],m['objects'],m['history'],m['chunks']]
   continue
  rows=data[h][m['cell']]
  assert len(rows)==int(m['cycle']) and int(m['runs'])==3
  rows.append(m)
 assert h==2 and data[0].keys()==data[1].keys() and len(data[0])==len(ids[0])==4 and ids[0]==ids[1]
 assert all(len(q)==6 for r in data.values() for q in r.values())
 d[arm]=data
 ident[arm]=ids
assert ident['base']==ident['alias']==ident['native']
print('cell\tmetric\tbase\tnative\tnativeP0\tnativeP1\taliasP0\taliasP1')
for c in sorted(d['base'][0]):
 assert len({tuple(row[k] for k in ('manifests','chunks','snapshots')) for a in d.values() for r in a.values() for row in r[c]})==1
 for key in ('cpuNS','wallNS','allocB','allocs'):
  row=[[median(int(m[key]) for m in a[i][c]) for i in range(2)] for a in d.values()]
  print(c,key,median(row[0]),median(row[1]),*[round(x/row[0][i],6) for arm in row[1:] for i,x in enumerate(arm)],sep='\t')
