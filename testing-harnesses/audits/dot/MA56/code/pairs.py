from pathlib import Path
from collections import defaultdict
import re,sys
from statistics import median
axis=sys.argv[1] if len(sys.argv)>1 else 'bench'
against=sys.argv[2] if len(sys.argv)>2 else 'stock'
cells=defaultdict(dict)
for file in sorted(Path("raw").glob(axis+"-*-*.txt")):
    _, mode, trial = file.stem.split("-")
    if not trial.isdigit(): continue
    for line in file.read_text().splitlines():
        match=re.match(r"BenchmarkMA56(\S+)\s+\d+\s+([.\d]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
        if not match: continue
        cell,t,b,a=match.groups()
        cells[cell,mode][trial]=(float(t),int(b),int(a))
print(f"case\tmode\tpairs\t{against}_ms\tvariant_ms\tpaired_time_ratio\tmin_ratio\tmax_ratio\t{against}_B\tvariant_B")
for (cell,mode),current in sorted(cells.items()):
    if mode==against or (cell,against) not in cells: continue
    stock=cells[cell,against]
    k=sorted(set(stock)&set(current))
    if not k: continue
    r=[current[t][0]/stock[t][0] for t in k]
    row=(cell,mode,len(k),median(stock[t][0] for t in k)/1e6,median(current[t][0] for t in k)/1e6,median(r),min(r),max(r),median(stock[t][1] for t in k),median(current[t][1] for t in k))
    print(*[round(x,6) if isinstance(x,float) else x for x in row],sep="\t")
