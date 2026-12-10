from pathlib import Path
from statistics import median
from collections import defaultdict
p=Path(__file__).parent
data=defaultdict(dict)
for f in (p/'raw').glob('[124]-[0-6]-*.log'):
 m,r,a=f.stem.split('-')
 seen=defaultdict(int)
 for line in f.read_text().splitlines():
  if 'MA932 name=' not in line:continue
  d=dict(x.split('=',1) for x in line.split('MA932 ',1)[1].split())
  name=d['name'];i=seen[name];seen[name]+=1
  data[m,name][int(r),a,i]=d
assert len(data)==6
for k,v in sorted(data.items()):
 assert len(v)==28
 for r in range(7):
  for i in range(2):
   for field in ['digest','wire','refs','requests']:
    assert v[r,'base',i][field]==v[r,'candidate',i][field]
 stats=[]
 for key in ('cpu','wall','B','N'):
  pairs=[sum(int(v[r,'candidate',i][key]) for i in range(2))/sum(int(v[r,'base',i][key]) for i in range(2)) for r in range(7)]
  stats.append((round(median(pairs),3),sum(x<1 for x in pairs)))
 print(k,stats)
print('signed measured',sum(int(x['requests']) for c in data.values() for x in c.values()))
