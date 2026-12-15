from collections import defaultdict
from pathlib import Path
import re,statistics,sys
d=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'n=(\d+) codec=(\w+) arm=(\d+) round=(\d+) ns=(\d+) alloc=(\d+) mallocs=(\d+)',l)
    if m:
        n,k,a,r,ns,b,g=m.groups()
        d[int(n),k,int(a)][int(r)]=(int(ns),int(b),int(g))
for k,v in sorted(d.items()):
    print(k,tuple(int(statistics.median(x)) for x in zip(*v.values())),
          'timing_wins',sum(x[0]<d[k[0],k[1],0][r][0] for r,x in v.items()))
