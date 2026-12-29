#!/usr/bin/env python3
"""Check exact host-allocated pack bytes versus encoded physical cost on the same native panel."""
import sys,re,itertools,json,hashlib
from fractions import Fraction as F
from pathlib import Path
raw=Path(sys.argv[1]).read_bytes();W=[F(x) for x in ['0','1/64','1/16','1/4','1','4','16','64']];out=[]
for g in raw.decode().split('subset=')[1:]:
 rows=[(m.group(1),*map(int,m.groups()[1:])) for m in re.finditer(r'actual lanes=\[([^]]+)\] stored=(\d+) allocated=(\d+) wholeLogical=(\d+) 3selectedLogical=(\d+)',g)]
 want=int(re.search(r'arms=(\d+)',g.splitlines()[0]).group(1));assert len(rows)==want
 changed=[]
 for a,b in itertools.product(W,repeat=2):
  a1,a2=(min(rows,key=lambda r:(r[i]+a*r[3]+b*r[4],r[0])) for i in [1,2])
  if a1!=a2:changed.append([str(a),str(b),a1,a2])
 out.append(dict(arms=want,grid=len(W)**2,winnerChanges=changed,maxAllocatedOverhead=max(r[2]-r[1] for r in rows)))
assert [r['arms'] for r in out]==[54,18]
print(json.dumps(dict(panelSHA256=hashlib.sha256(raw).hexdigest(),subsets=out),sort_keys=True,separators=(',',':')))
