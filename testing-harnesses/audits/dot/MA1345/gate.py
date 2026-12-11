from collections import defaultdict
from pathlib import Path
import re,statistics,sys
r=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    if 'MA1344 lane=' not in l:continue
    d=dict(re.findall(r'(\w+)=([\w-]+)',l))
    r[d['lane'],int(d['mode'])][int(d['pair'])]=tuple(int(d[k]) for k in ('alloc','ns'))
for lane in ('tiny-source','mixed-4k','pack-v1-source'):
    a=[r[lane,0][i] for i in range(7)];b=[r[lane,2][i] for i in range(7)]
    ratio=statistics.median(p[0] for p in b)/statistics.median(p[0] for p in a)
    slower=sum(y[1]>x[1]*1.1 for x,y in zip(a,b))
    print(lane,'one-pass allocated ratio',ratio,'slow pairs >10%',slower)
    if ratio>.8 or slower>=5:raise SystemExit('one-pass holdout gate missed')
