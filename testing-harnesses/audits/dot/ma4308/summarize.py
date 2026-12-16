from collections import defaultdict
from statistics import median
from sys import argv
import re
d=defaultdict(dict)
for l in open(argv[1]):
    if 'MA4308 physical' not in l:continue
    x=dict(re.findall(r'(\w+)=([\w.-]+)',l))
    row=d[x['layout'],x['warm']]
    k=int(x['arm']),int(x['round'])
    assert k not in row
    row[k]=tuple(int(x[i]) for i in ('calls','bytes','temp','ns','alloc'))
assert len(d)==6 and all(len(z)==24 for z in d.values())
print('arms lexical-single:physical-single:256-gap:512-gap; layout cacheHits ReadAts stored_B readerBuf_B elapsed_ns alloc_B winsVsLexical')
for k,z in sorted(d.items()):
    print(*k,*(':'.join(str(round(median(z[a,j][i] for j in range(6)))) for a in range(4)) for i in range(5)),
          ':'.join(str(sum(z[a,j][3]<z[0,j][3] for j in range(6))) for a in (1,2,3)))
