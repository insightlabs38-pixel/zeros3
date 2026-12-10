from pathlib import Path
from collections import defaultdict
from statistics import median
p=Path(__file__).parent
m=defaultdict(dict)
for l in (p/'raw/matrix.log').read_text().splitlines():
 if 'MA937 shape=' not in l:continue
 q=dict(x.split('=',1) for x in l.split('MA937 ',1)[1].split())
 m[q['shape']][int(q['pair']),int(q['arm'])]=q
assert len(m)==3
keys='backingParse backingParseBytes parseCPU parseWall backingResolve backingResolveBytes resolveCPU resolveWall B N'.split()
for k,v in sorted(m.items()):
 assert len(v)==20
 print(k,'reported parse calls/bytes',v[0,0]['parseCalls'],v[0,0]['parseBytes'],'base combined alloc',int(median(int(v[r,0]['B']) for r in range(5))))
 for a in range(1,4):
  print(a,dict(zip(keys,[round(median(int(v[r,a][q])/int(v[r,0][q]) for r in range(5)),3) for q in keys])))
