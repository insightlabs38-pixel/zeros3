from collections import defaultdict
from pathlib import Path
import re,statistics,sys
d=defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'profile=(\d+) pace=(\d+) slots=(\d+) correct=(\w+) round=(\d+) arm=(\d+) ns=(\d+) bytes=(\d+) gets=(\d+)',line)
    if m:
        f,p,slots,c,r,a,n,b,g=m.groups();d[int(f),int(p),int(slots),c,int(a)][int(r)]=(int(n),int(b),int(g))
for k in sorted({x[:4] for x in d}):
    base=d[*k,0]
    print(k,[(round(statistics.median(x[0] for x in d[*k,a].values())/1e6,2),
              sum(x[0]<base[r][0] for r,x in d[*k,a].items()),
              sorted({x[1:] for x in d[*k,a].values()})) for a in range(3)])
