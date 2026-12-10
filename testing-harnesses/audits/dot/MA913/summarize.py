from pathlib import Path
from collections import defaultdict
m=defaultdict(dict)
for l in (Path(__file__).parent/'raw/matrix.log').read_text().splitlines():
 if 'MA913 family=' not in l:continue
 q={k:int(v) for k,v in (x.split('=',1) for x in l.split('MA913 ',1)[1].split())}
 m[q['family'],q['width'],q['keep']][q['bits']]=q
assert len(m)==18
for (f,w,k),r in sorted(m.items()):
 assert len(r)==4
 baseline=r[0]
 print(('curl','nginx','jq')[f],w,k,'pct metadata/full and object delta',[
   (b, round(100*(r[b]['metadata']/baseline['metadata']-1),4),
    round(100*(r[b]['full']/baseline['full']-1),4),r[b]['metaObjects']-baseline['metaObjects']) for b in (3,5,7)
 ])
