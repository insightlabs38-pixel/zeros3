"""Print complete signed inventory groups, separating timing and two heap metrics."""
import sys
import re
from statistics import median
for path in sys.argv[1:]:
    rows=re.findall(r'MA4816 paged=(true|false) n=(\d+) round=(\d+) arm=(\d+) ns=(\d+) process_alloc=(\d+) retained=(-?\d+)',open(path).read())
    d={(page,int(n),int(r),int(a)):tuple(map(int, vals)) for page,n,r,a,*vals in rows}
    assert len(rows)==len(d)==36
    print(path)
    for page in ('false','true'):
        for n in (64,24000):
            for a in (0,1,2):
                obs=[d[page,n,r,a] for r in range(3)]
                print(f"paged={page} rows={n} arm={a} median(ns, process allocated, retained delta):",
                      [median(x) for x in zip(*obs)])
            print('wins vs both controls (time/allocated/retained)',
                  [sum(d[page,n,r,1][i]<min(d[page,n,r,0][i],d[page,n,r,2][i])
                       for r in range(3)) for i in range(3)])
