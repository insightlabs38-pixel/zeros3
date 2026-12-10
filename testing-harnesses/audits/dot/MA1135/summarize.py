from collections import defaultdict
from pathlib import Path
from statistics import median
from sys import argv
import re

d=defaultdict(list)
for l in Path(argv[1]).read_text().splitlines():
    if 'round=' not in l or 'alloc=' not in l:continue
    v={k:int(x) for k,x in re.findall(r'([a-z_]+)=(\d+)',l)}
    d[v['round'], v['stride']].append(v)
for mode in (8,16,32):
    ratios={k:[] for k in ('cpu','alloc')}
    for r in range(3):
        variant,=d[r,mode]; control=d[r,0]
        assert len(control)==2 and all(v['signed']==variant['signed'] for v in control)
        for k in ratios: ratios[k].append(variant[k]/median(v[k] for v in control))
    print(mode,[(k,tuple(round(x,3) for x in v)) for k,v in ratios.items()])
