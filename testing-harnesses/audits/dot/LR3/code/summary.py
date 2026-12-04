"""Summarize LR3 development and frozen holdout Go receipts by matched round."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys

observed=defaultdict(dict)
build=defaultdict(list)
for filename in sys.argv[1:]:
    for line in Path(filename).read_text().splitlines():
        if line.startswith('round='):
            round_=int(line[6:])
        row=re.match(r'BenchmarkLR3(Routing|Holdout)/(?:\w+-)?runs-(\d+)/hit-(\d+)/(\w+)-\d+\s+\d+\s+([\d.]+) ns/op',line)
        if row:
            panel,n,h,variant,ns=row.groups()
            meta=re.search(r'([\d.]+) candidates/query\s+(\d+) extra-bytes',line)
            m=(float(meta[1]),int(meta[2])) if meta else (0,0)
            observed[panel,int(n),int(h),variant][round_]=(float(ns),*m)
        row=re.match(r'BenchmarkLR3Build/(\w+)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',line)
        if row:
            v,ns,mem,n=row.groups()
            build[v].append((float(ns),int(mem),int(n)))
print('panel\truns\thit_pct\trouter\tstock_ns\trouter_ns\tpaired_pct\tpair_min_pct\tpair_max_pct\tcandidates/query\textra_bytes')
for (panel,n,h,v),d in sorted(observed.items()):
    if v=='native':continue
    stock=observed[panel,n,h,'native']
    expected=3 if panel=='Holdout' else 5
    assert list(d)==list(stock)==list(range(1,expected+1)),(panel,n,h,v,list(d),list(stock))
    ns,cand,mem=map(median,zip(*d.values()))
    paired=[100*(d[i][0]/stock[i][0]-1) for i in d]
    print(f'{panel}\t{n}\t{h}\t{v}\t{median(x[0] for x in stock.values()):g}\t{ns:g}\t{median(paired):.1f}\t{min(paired):.1f}\t{max(paired):.1f}\t{cand:g}\t{mem}')
for v,rows in sorted(build.items()):
    if len(rows)==5:
        ns,mem,n=map(median,zip(*rows))
        print(f'# build {v}: {ns:g} ns/op, {mem} B/op, {n} allocs/op')
