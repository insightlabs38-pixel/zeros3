from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for l in (Path(__file__).parent/'raw/matrix.log').read_text().splitlines():
 if 'capacity ' in l: print(l.split('capacity ',1)[1])
 if 'MA923 shape=' not in l:continue
 q=dict(x.split('=',1) for x in l.split('MA923 ',1)[1].split())
 m[q['shape'],q['mode']][int(q['round']),int(q['arm'])]=q
assert len(m)==15
for k,v in sorted(m.items()):
 assert len(v)==21
 print(k,[(round(median(int(v[r,a]['cpu'])/int(v[r,0]['cpu']) for r in range(7)),3),round(median(int(v[r,a]['wall'])/int(v[r,0]['wall']) for r in range(7)),3)) for a in (1,2)])
