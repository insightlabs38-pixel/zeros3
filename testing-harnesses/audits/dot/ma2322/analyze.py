from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
a=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if "MA2322 row " not in l:continue
 v=dict(x.split('=',1) for x in l.partition("MA2322 row ")[2].split())
 k=v['source'],int(v['kib']),int(v['mode']),int(v['reserve'])
 rep,wave=int(v['rep']),int(v['wave'])
 assert (rep,wave) not in a[k]
 a[k][rep,wave]=v
assert len(a)==30
assert all(set(v)=={(r,w) for r in range(3) for w in range(10)} for v in a.values())
print("source kib arm reserve expected warmed_cached body_gets")
for (source,kib,mode,reserve),rs in sorted(a.items()):
 want=4 if kib*1024+128<=((2<<20)-reserve)//16 else 0
 got={int(rs[r,w]["cached"]) for r in range(3) for w in range(2,10)}
 assert got=={want}
 backend=median(sum(int(rs[r,w]["gets"]) for w in range(10)) for r in range(3))
 print(source,kib,mode,reserve,want,*got,backend)
