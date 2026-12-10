from pathlib import Path
from collections import defaultdict
from statistics import median
root=Path(__file__).parent
m=defaultdict(dict)
for r in range(4):
 for arm in ('base','candidate'):
  for l in (root/'raw'/f'{r}-{arm}.log').read_text().splitlines():
   if 'MA941 name=' not in l:continue
   d=dict(x.split('=',1) for x in l.split('MA941 ',1)[1].split())
   m[d['name'],d['source']][r,arm]=d
assert len(m)==6
for k,v in sorted(m.items()):
 assert len(v)==8
 for r in range(4):
  for key in ('input','digest','rep'):
   assert v[r,'base'][key]==v[r,'candidate'][key],(k,r,key)
 print(k,'pack',v[0,'base']['input'],'root',v[0,'base']['rep'])
 for key in ('cpu','wall','B','N','gc','backingCalls','backingBytes'):
  a,b=([int(v[r,arm][key]) for r in range(4)] for arm in ('base','candidate'))
  print(key,'medians',int(median(a)),int(median(b)),'paired',round(median(y/x for x,y in zip(a,b) if x),3) if sum(a) else None,'wins',sum(y<x for x,y in zip(a,b)))
