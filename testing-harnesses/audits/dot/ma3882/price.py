from collections import defaultdict
from pathlib import Path
import re
import statistics
import sys
rss=defaultdict(list)
for line in Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'name=(\w+) warm=(\w+) shape=([\w-]+) round=(\d+) arm=(\d+) ns=(\d+) alloc=(\d+) fetch=(\d+)',line)
    if m:
        fam,warm,sh,rd,a,ns,al,ft=m.groups()
        rss[fam,warm,sh,int(a)].append((int(ns),int(al),int(ft)))
for f,w,sh in sorted({k[:3] for k in rss}):
    print(f,w,sh,*[tuple(int(statistics.median(y)) for y in zip(*rss[f,w,sh,a])) for a in (0,3,4,5)])
