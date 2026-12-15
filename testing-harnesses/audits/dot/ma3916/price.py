from collections import defaultdict
from pathlib import Path
import re,statistics as s,sys
d=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'name=(\S+) whole=(\w+) physical-sort=(\w+) round=(\d+) ns=(\d+) alloc=(\d+) calls=(\d+) bytes=(\d+) records=(\d+)',l)
    if m:
        f,w,a,r,ns,b,c,n,g=m.groups()
        d[f,w,a][int(r)]=(int(ns),int(b),int(c),int(n),int(g))
for k,v in sorted(d.items()):
    print(k,tuple(int(s.median(x)) for x in zip(*v.values())),
          'paired time wins',sum(v[i][0]<d[k[0],k[1],'false'][i][0] for i in v))
