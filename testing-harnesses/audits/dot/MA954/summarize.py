from pathlib import Path
from collections import defaultdict
from statistics import median
p=Path(__file__).parent
m=defaultdict(dict)
for l in (p/'raw/matrix.log').read_text().splitlines():
 if 'MA954 target=' not in l:continue
 q=dict(x.split('=',1) for x in l.split('MA954 ',1)[1].split())
 m[int(q['target']),q['lane']][int(q['round']),int(q['arm'])]=q
assert len(m)==12
for k,v in sorted(m.items()):
 assert len(v)==10
 print(k,end=' ')
 for key in ('bytes','packedBytes','packedCalls','wall','B'):
  x=[int(v[r,0][key]) for r in range(5)]
  y=[int(v[r,2][key]) for r in range(5)]
  ratio=[b/a for a,b in zip(x,y) if a]
  normalized=4 if key in ('bytes','packedBytes','packedCalls') else 1
  print(key,f'{median(x)/normalized:g}→{median(y)/normalized:g}',round(median(ratio),3) if ratio else None,end='; ')
 print()
