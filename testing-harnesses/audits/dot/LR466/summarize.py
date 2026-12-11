import collections,re,statistics,sys
from pathlib import Path
data=collections.defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'LR466-read' not in l:continue
 d=dict(re.findall(r'(\w+)=([\w-]+)',l))
 k=d['lane'],int(d['span']),d['mode']
 data[k][int(d['round'])]=(int(d['ns'])/int(d['n']),int(d['alloc'])/int(d['n']))
print('lane span mode us_per_read bytes_alloc better_us_vs_deflate')
for k,d in sorted(data.items()):
 assert len(d)==6
 b=data[k[:2]+('deflate',)]
 print(*k, round(statistics.median(a for a,_ in d.values())/1000,2),
       round(statistics.median(a for _,a in d.values())),
       sum(d[i][0]<b[i][0] for i in range(6)))
