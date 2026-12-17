"""Report complete paired native samples only, checking ordered identity."""
from collections import defaultdict
import re
from statistics import median
import sys
LABELS=("buffered unknown A","stream keys","buffered unknown B","buffered known","buffer known + keys")
for p in sys.argv[1:]:
    groups=defaultdict(dict)
    for n,r,a,w,t,b,h,s in re.findall(r"MA4812 n=(\d+) round=(\d+) arm=(\d+) wire=(\d+) decode_ns=(\d+) heap_allocated=(\d+) retained_delta=(-?\d+) keysha=([0-9a-f]{64})",open(p).read()):
        k=(int(r),int(a));g=groups[int(n)]
        assert k not in g,k
        g[k]=[int(w),int(t),int(b),int(h),s]
    assert set(groups)=={40000,150000}
    print(p)
    for n,g in groups.items():
        assert len(g)==20 and len({x[0] for x in g.values()})==len({x[4] for x in g.values()})==1
        print("rows",n,"decode ns / total allocated bytes / retained delta bytes")
        for a,label in enumerate(LABELS):
            vals=[g[r,a] for r in range(4)]
            print(label,[median(x) for x in zip(*(v[1:4] for v in vals))])
        for a in (1,4):
            print(f"{LABELS[a]} wins vs all stock (time/bytes/retained)",[
                sum(g[r,a][i]<min(g[r,0][i],g[r,2][i],g[r,3][i]) for r in range(4)) for i in (1,2,3)])
