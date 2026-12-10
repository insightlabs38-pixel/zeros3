from collections import defaultdict
from pathlib import Path
from statistics import median
m=defaultdict(dict)
for x in (Path(__file__).parent/'raw/matrix.log').read_text().splitlines():
 if 'MA860 case=' not in x:continue
 d={k:(int(v) if v.isdecimal() else v) for k,v in (i.split('=') for i in x.split('MA860 ',1)[1].split())}
 m[d['case'],d['phase']][d['r'],d['mode']]=d
assert len(m)==8
for k,v in m.items():
 assert len(v)==14 and len({(q['digest'],q['refs'],q['count']) for q in v.values()})==1
 print(*k,'per batch',v[0,0]['count'],'refs',v[0,0]['refs'],
  'paired CPU/wall/B/N',[round(median(v[r,1][i]/v[r,0][i] for r in range(7)),3) for i in ('cpu','wall','B','N')],
  'CPU wins',sum(v[r,1]['cpu']<v[r,0]['cpu'] for r in range(7)))
