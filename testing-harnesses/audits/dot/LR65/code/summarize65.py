from collections import defaultdict
from statistics import median
from pathlib import Path
import sys
p=defaultdict(list);c=defaultdict(list)
for f in map(Path,sys.argv[1:]):
 for s in f.read_text().splitlines():
  r=s.split(': ',1)[-1].split('\t')
  if r[0]=='sample65':p[(r[1],r[2])].append(tuple(map(int,r[3:-1]))+(r[-1],))
  elif r[0]=='cache65':c[(r[1],int(r[2]))].append(tuple(map(int,r[3:])))
print('history\tlayout\truns\tencoded_B\tframes\toperations\tresidual_B\tnonzero_B\tresident_B\tcompile_us\tp50_ns\tp95_ns\tp95_min_ns\tp95_max_ns\tread_receipt_sha256')
for (h,m),v in sorted(p.items()):
 assert len({x[:6] for x in v})==1
 assert len({x[-1] for x in v})==1
 print(h,m,len(v),*v[0][:6],*[int(median(x[i] for x in v)) for i in (6,7,8)],min(x[8] for x in v),max(x[8] for x in v),v[0][-1],sep='\t')
if c:
 print('# layout\tbudget\trequests\thits\tevictions\tadmissions\tresident')
 for (m,b),v in sorted(c.items()):
  assert len(set(v))==1,(m,b,v)
  print(m,b,*v[0],sep='\t')
