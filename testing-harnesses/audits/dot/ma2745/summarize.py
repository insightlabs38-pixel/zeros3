from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json
r=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2745 live_share=' not in l:continue
 row=dict(v.split('=',1) for v in l.split('MA2745 ',1)[1].split())
 k=(int(row['live_share']),row['pair'])
 assert row['arm'] not in r[k]
 r[k][row['arm']]=row
out={}
for live in (10,62):
 rows=[r[live,str(i)] for i in range(6)]
 heap=r[live,'heap']
 exact=None
 for pair in rows+[heap]:
  assert set(pair)=={'stock','compact'}
  for v in pair.values():
   x={k:v[k] for k in ('groups','copied','bytes','retired','sha256')}
   if exact is None:exact=x
   assert exact==x,(exact,x)
 t={'exact':exact,'pre_append_gc_heap_delta':{a:int(v['live_delta']) for a,v in heap.items()}}
 for k in ('elapsed_ns','cpu_ns','alloc'):
  base=[int(p['stock'][k]) for p in rows];alt=[int(p['compact'][k]) for p in rows]
  rr=[b/a for a,b in zip(base,alt)]
  t[k]=dict(stock=median(base),compact=median(alt),paired_median_ratio=median(rr),wins=sum(x<1 for x in rr),ratios=rr)
 out[live]=t
assert len(r)==14
print(json.dumps(out,sort_keys=True,indent=2))
