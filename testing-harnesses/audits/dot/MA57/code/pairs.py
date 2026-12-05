from pathlib import Path
from collections import defaultdict
from statistics import median
import re,sys
axis=sys.argv[1]
against=sys.argv[2] if len(sys.argv)>2 else 'stock'
cells=defaultdict(dict)
for f in Path('raw').glob(axis+'-*-*.txt'):
    _,m,q=f.stem.split('-')
    if not q.isdigit(): continue
    for line in f.read_text().splitlines():
        x=re.match(r"^BenchmarkMA57(\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
        if x:
            c,ns,b,a=x.groups()
            cells[c,m][q]=float(ns),int(b),int(a)
print(f'case\tmode\tpairs\t{against}_ns\tvariant_ns\tratio\tmin_ratio\tmax_ratio\t{against}_B\tvariant_B\t{against}_allocs\tvariant_allocs')
for (c,m),xs in sorted(cells.items()):
    bs=cells.get((c,against))
    if m==against or not bs:continue
    same=set(xs)&set(bs)
    if not same:continue
    med=lambda j,ys: median(ys[q][j] for q in same)
    rr=[xs[q][0]/bs[q][0] for q in same]
    print(c,m,len(same),med(0,bs),med(0,xs),round(median(rr),4),round(min(rr),4),round(max(rr),4),med(1,bs),med(1,xs),med(2,bs),med(2,xs),sep='\t')
