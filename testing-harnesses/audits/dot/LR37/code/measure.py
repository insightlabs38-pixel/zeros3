from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys
split=sys.argv[1]
data=defaultdict(dict)
for f in sorted(Path('raw').glob(f'{split}-timing-*.txt')):
    rep=int(f.stem.rsplit('-',1)[-1])
    for line in f.read_text().splitlines():
        m=re.search(r'^BenchmarkLR37File/([^\s/]+)/([^\s/]+)/([^\s]+)\s+\d+\s+([0-9.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',line)
        if m:
            name, mode, op, ns, b, a=m.groups()
            data[name,mode,op][rep]=(float(ns),int(b),int(a))
print('family\tmode\top\tpairs\tmedian_ns\tB/op\tallocs/op\tratio_stock\tmin_ratio\tmax_ratio')
for (name,mode,op),c in sorted(data.items()):
    s=data[name,'stock','decode' if op=='decode-prealloc' else op]
    same=sorted(set(c)&set(s))
    if not same: continue
    ratios=[c[i][0]/s[i][0] for i in same]
    n,b,a=map(median,zip(*c.values()))
    print(name,mode,op,len(same),n,b,a,round(median(ratios),4),round(min(ratios),4),round(max(ratios),4),sep='\t')
