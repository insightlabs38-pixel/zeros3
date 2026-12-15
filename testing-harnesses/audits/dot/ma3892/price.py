from collections import defaultdict
from pathlib import Path
import re,statistics,sys
d=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'probes=(\d+) pieces=(\d+) round=(\d+) arm=(\d+) ns=(\d+) alloc=(\d+) mallocs=(\d+)',l)
    if m:
        p,n,r,a,ns,b,g=map(int,m.groups());d[p,n,a][r]=(ns,b,g)
for k,v in sorted(d.items()):
    print(k,tuple(int(statistics.median(x)) for x in zip(*v.values())),
          'timing_wins',sum(v[i][0]<d[k[0],k[1],0][i][0] for i in v))
