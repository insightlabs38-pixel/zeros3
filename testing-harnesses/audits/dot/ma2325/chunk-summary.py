from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
batch=sys.argv[2] if len(sys.argv)>2 else "2325"
a=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if ('MA'+batch+' chunk ') not in l: continue
 d=dict(x.split('=',1) for x in l.partition(('MA'+batch+' chunk '))[2].split())
 if d['seq']!='4' or d['kind'] not in ['whole-8','mixed-8']: continue
 k=d['source'].split('-')[0],int(d['total']),d['kind'],int(d['mode'])
 rep=int(d['rep'])
 assert rep not in a[k]
 a[k][rep]=[int(d[x]) for x in ('hits','admits','evictions')]
assert len(a)==40 and all(set(x)=={0,1,2} for x in a.values())
print("source decoded_bytes trace arm hits admits evictions")
for k,v in sorted(a.items()):print(*k, *map(median,zip(*v.values())))
