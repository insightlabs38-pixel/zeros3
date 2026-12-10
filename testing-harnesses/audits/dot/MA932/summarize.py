from pathlib import Path
from collections import defaultdict
from statistics import median
root=Path(__file__).parent
matrix=defaultdict(dict)
for r in range(5):
 for arm in ('base','candidate'):
  for l in (root/'raw'/f'{r}-{arm}.log').read_text().splitlines():
   if 'MA932 name=' not in l:continue
   d=dict(x.split('=',1) for x in l.split('MA932 ',1)[1].split())
   matrix[d['name'],d['lane']][r,arm]=d
assert len(matrix)==6
for k,rows in sorted(matrix.items()):
 assert len(rows)==10
 for i in range(5):
  for j in ('digest','refs','wire','requests'):
   assert rows[i,'base'][j]==rows[i,'candidate'][j],(i,j,k)
 def metric(arm,k):return [int(rows[r,arm][k]) for r in range(5)]
 mult=[round(median(a/b for a,b in zip(metric('candidate',p),metric('base',p))),3) for p in ('cpu','wall','B','N')]
 wins=sum(a<b for a,b in zip(metric('candidate','cpu'),metric('base','cpu')))
 print(*k,'ratios CPU/Wall/Bytes/Allocs',mult,'CPU wins',wins,
  'bytes per request median (base,candidate)',*[int(median(metric(a,'B'))/int(rows[0,a]['requests'])) for a in ('base','candidate')])
print('signed measured',sum(int(q['requests']) for x in matrix.values() for q in x.values()))
for r in range(5):
 a=[]
 for mode in ("base","candidate"):
  group={}
  for line in (root/"raw"/f"{r}-{mode}.log").read_text().splitlines():
   if 'MA932 roster fixture=' not in line: continue
   q=dict(s.split('=',1) for s in line.split('MA932 roster ',1)[1].split())
   group[q['fixture']]=q
  assert len(group)==4
  a.append(group)
 for f in a[0]:
  x,y=a[0][f],a[1][f]
  assert x['nativeRoot']==y['nativeRoot'],f
  if r==0: print('roster',f,'root',x['nativeRoot'],'row sizes',x['rowSize'],y['rowSize'],'ref caps',x['refCap'],y['refCap'])
