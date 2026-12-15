from collections import defaultdict
from pathlib import Path
import re,statistics,sys
d=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'MA3868 price mode=(\d+) state=(\w+) shape=(\w+) n=(\d+) v2=(\w+) round=(\d+) ns=(\d+) alloc=(\d+) mallocs=(\d+)',l)
    if m:
        a,st,sh,n,v,r,ns,b,g=m.groups()
        if n=='1537' and st=='indexed' and sh in ('whole','late','index'):
            d[v,st,sh,a][int(r)]=(int(ns),int(b),int(g))
    else:
        m=re.search(r'MA3868 index n=(\d+) unique-prefixes=(\d+) codec=(\w+) round=(\d+) arm=(\d+) ns=(\d+) alloc=(\d+) mallocs=(\d+)',l)
        if m:
            n,p,k,r,a,ns,b,g=m.groups()
            d['idx'+n,p,k,a][int(r)]=(int(ns),int(b),int(g))
for key,v in sorted(d.items()):
    base=d[*key[:3],'0']
    print(key,'median',tuple(int(statistics.median(t)) for t in zip(*v.values())),
          'paired_wins',tuple(sum(v[i][j]<base[i][j] for i in v) for j in range(3)),len(v))
