from collections import defaultdict
from pathlib import Path
import re,statistics,sys
d=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'slots=(\d+) correct=(\w+) round=(\d+) arm=(\d+) ns=(\d+) bytes=(\d+) gets=(\d+)',l)
    if m:
        slots,c,r,a,n,b,g=m.groups()
        d[slots,c,a][int(r)]=(int(n),int(b),int(g))
for slots,c in sorted({k[:2] for k in d}):
    for a in ('0','1','2'):
        w=d[slots,c,a]; b=d[slots,c,'0']; assert w.keys()==b.keys()
        print(slots,c,a,'median_ms',round(statistics.median(v[0] for v in w.values())/1e6,3),
              'wire',sorted({v[1:] for v in w.values()}),'strict_paired_wins',sum(w[i][0]<b[i][0] for i in w))
