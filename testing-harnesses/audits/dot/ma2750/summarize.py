from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json
rows=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2750 shape=' not in l:continue
 r=dict(x.split('=',1) for x in l.split('MA2750 ',1)[1].split());k=r['shape'],int(r['pair'])
 assert r['arm'] not in rows[k];rows[k][r['arm']]=r
out={}
for shape in ('dense','default','growth','tomb'):
 t={'exact':None}
 for i in range(4):
  x=rows[shape,i];assert set(x)=={'stock','guard'}
  for d in x.values():
   exact={k:d[k] for k in ('start_groups','full','end_groups','start_bytes','end_bytes','survivors','sha256')}
   if t['exact'] is None:t['exact']=exact
   assert t['exact']==exact,(shape,i,t['exact'],exact)
 for f in ('bytes_copied','groups_compacted','elapsed_ns'):
  a=[int(rows[shape,i]['stock'][f]) for i in range(4)]
  b=[int(rows[shape,i]['guard'][f]) for i in range(4)]
  t[f]=dict(stock=median(a),guard=median(b),wins=sum(x<y for x,y in zip(b,a)))
 out[shape]=t
assert len(rows)==16
print(json.dumps(out,sort_keys=True,indent=2))
