import collections,re,statistics,sys
from pathlib import Path
r=collections.defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'LR467-read ' not in l:continue
 d=dict(re.findall(r'(\w+)=([\w-]+)',l))
 k=d['lane'],d['mix'],d['mode']
 r[k][int(d['round'])]=(int(d['p50']),int(d['p95']),int(d['alloc'])/int(d['n']))
print("lane mix mode p50_us p95_us allocated_B p50_wins_vs_deflate p95_wins")
for k,v in sorted(r.items()):
 d=r[k[:2]+('deflate',)]
 assert len(v)==len(d)==6
 print(*k,round(statistics.median(a[0] for a in v.values())/1000,1),
  round(statistics.median(a[1] for a in v.values())/1000,1),
  round(statistics.median(a[2] for a in v.values())),
  *(sum(v[i][j]<d[i][j] for i in range(6)) for j in (0,1)))
