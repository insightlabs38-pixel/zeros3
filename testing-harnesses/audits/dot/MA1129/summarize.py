from collections import defaultdict
from statistics import median
from pathlib import Path
from sys import argv
import re
q=defaultdict(list)
for line in Path(argv[1]).read_text().splitlines():
    if 'aux=' not in line or 'cpu=' not in line:
        continue
    v={a:int(b) for a,b in re.findall(r'([a-z_]+)=(\d+)',line)}
    if 'live_pre' in v:
        v['live_delta']=v['live_post']-v['live_pre']
    q[v['aux'],v['rotate'],v['mode']].append(v)
for aux in sorted({k[0] for k in q}):
    for key in ('cpu','alloc','pq_hits','sst_hits','root_hits','peak_roots','roots','total','live_delta'):
        ctrl=[];treat=[]
        for r in range(4):
            a,b=q[aux,r,3],q[aux,r,7]
            assert a and b
            ctrl.append(median(v[key] for v in a))
            treat.append(median(v[key] for v in b))
        print(aux,key,*[round(x,3) for x in (median(ctrl),median(treat))], 'round_ratios',
              *[round(t/c,3) if c>0 else '-' for t,c in zip(treat,ctrl)])
