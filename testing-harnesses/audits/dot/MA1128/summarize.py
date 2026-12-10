from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys

scores=defaultdict(list)
for line in Path(sys.argv[1]).read_text().splitlines():
    if 'aux=' not in line or 'cpu=' not in line:
        continue
    d={k:int(v) for k,v in re.findall(r'([a-z_]+)=(\d+)',line)}
    scores[d['aux'],d['rotate'],d['mode']].append(d)

keys=sorted({n for n,_,_ in scores})
print('aux mode cpu_ratio alloc_ratio epochs pq_end sst_end pq_hits sst_hits root_hits root_peak')
for n in keys:
    controls=[scores[n,i,0] for i in range(3)]
    assert all(len(c)==2 for c in controls), (n,'missing duplicated control')
    print('A/A',n,'cpu',*[round(max(v['cpu'] for v in c)/min(v['cpu'] for v in c),3) for c in controls], 'alloc',*[round(max(v['alloc'] for v in c)/min(v['alloc'] for v in c),3) for c in controls])
    for mode in (1,2,3):
        rows=[]
        for i,c in enumerate(controls):
            v,=scores[n,i,mode]
            assert all(x['signed']==v['signed'] for x in c)
            r=[v[k]/median(x[k] for x in c) for k in ('cpu','alloc')]
            rows.append((r,v))
        def span(xs):
            return f'{min(xs):.3f}--{max(xs):.3f}'
        print(n,mode,span([r[0] for r,_ in rows]),span([r[1] for r,_ in rows]),len(rows),
              *[','.join(str(v[k]) for _,v in rows)
                for k in ('pq','sst','pq_hits','sst_hits','root_hits','peak_roots')])
