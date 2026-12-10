from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for l in (Path(__file__).parent/'raw/matrix.log').read_text().splitlines():
 if 'MA906 refs=' not in l:continue
 q=dict(x.split('=',1) for x in l.split('MA906 ',1)[1].split())
 m[int(q['refs']),q['codec'],q['mixed']][int(q['round']),int(q['arm'])]=q
assert len(m)==8
for k,v in sorted(m.items()):
 assert len(v)==28
 print(k,[tuple(round(median(int(v[r,a][p])/int(v[r,0][p]) for r in range(7)),3) for p in ('cpu','wall','B','N')) for a in range(1,4)])
