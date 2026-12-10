import bisect
from pathlib import Path
import re
import sys

text=Path(sys.argv[1]).read_text()
classes=list(map(int,re.search(r'SizeClassToSize = .*?\{([^}]+)\}',text).group(1).split(', ')))
def rounded(n):
    return classes[bisect.bisect_left(classes,n)]
def rows(extra):
    for n in range(128,513):
        nominal=1024+32+56+36*n+8*(n+1)
        estimate=rounded(36*n)+rounded(8*(n+1))+592
        cost=nominal+max(2048,nominal//4+extra)
        yield cost/estimate-1,n,cost,estimate
for extra in (0,256):
    a=sorted(rows(extra))
    print('extra',extra,'count',len(a),'under_15_percent',sum(t[0]<0.15 for t in a))
    for x,n,p,e in a[:12]:
        print(n,p,e,round(100*x,3))
