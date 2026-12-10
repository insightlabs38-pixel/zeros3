from pathlib import Path
from collections import defaultdict
from statistics import median
root=Path(__file__).parent
matrix=defaultdict(dict)
for r in range(7):
 for arm in ('base','candidate'):
  for l in (root/'raw'/f'{r}-{arm}.log').read_text().splitlines():
   if 'MA929 name=' not in l:continue
   d=dict(x.split('=',1) for x in l.split('MA929 ',1)[1].split())
   matrix[d['name'],d['lane']][r,arm]=d
assert len(matrix)==6
for k,rows in sorted(matrix.items()):
 assert len(rows)==14
 for i in range(7):
  for j in ('digest','refs','wire','requests'):
   assert rows[i,'base'][j]==rows[i,'candidate'][j],(i,j,k)
 def metric(arm,k):return [int(rows[r,arm][k]) for r in range(7)]
 mult=[round(median(a/b for a,b in zip(metric('candidate',p),metric('base',p))),3) for p in ('cpu','wall','B','N')]
 wins=sum(a<b for a,b in zip(metric('candidate','cpu'),metric('base','cpu')))
 print(*k,'ratios CPU/Wall/Bytes/Allocs',mult,'CPU wins',wins,
  'bytes per request median (base,candidate)',*[int(median(metric(a,'B'))/int(rows[0,a]['requests'])) for a in ('base','candidate')])
print('signed measured',sum(int(q['requests']) for x in matrix.values() for q in x.values()))
