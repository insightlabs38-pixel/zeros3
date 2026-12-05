from pathlib import Path
from statistics import median
from collections import defaultdict
import re
d=defaultdict(dict)
for f in Path('raw').glob('load-*-*.txt'):
    _,mode,rep=f.stem.split('-')
    if not rep.isdigit(): continue
    for line in f.read_text().splitlines():
        r=re.match(r'^BenchmarkLR37Load/(\d+)\s+\d+\s+([.\d]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',line)
        if r:
            n,t,b,a=r.groups()
            d[int(n),mode][int(rep)]=(float(t),int(b),int(a))
print('rows\tmode\tpairs\tmedian_ms\tbytes/op\tallocs/op\ttime_relative_to_stock\tmin_ratio\tmax_ratio')
for (n,mode),c in sorted(d.items()):
    times,m,a=map(median,zip(*c.values()));s=d[n,'stock']
    ratios=[x[0]/s[i][0] for i,x in c.items() if i in s]
    print(n,mode,len(ratios),round(times/1e6,5),m,a,round(median(ratios),4),round(min(ratios),4),round(max(ratios),4),sep='\t')
