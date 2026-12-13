from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json
pairs=defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2755 shape=' not in line:continue
 r=dict(x.split('=',1) for x in line.split('MA2755 ',1)[1].split())
 k=r['shape'],int(r['pair'])
 assert r['arm'] not in pairs[k]
 pairs[k][r['arm']]=r
shapes=('history','release')
assert set(pairs)=={(shape,k) for shape in shapes for k in range(6)}
out={}
for shape in shapes:
 q=[pairs[shape,i] for i in range(6)]
 exact=None
 for r in q:
  assert set(r)=={'owner','combined'}
  for x in r.values():
   sig={k:x[k] for k in ('retained','sha256')}
   if exact is None:exact=sig
   assert exact==sig
 result={'exact':exact}
 for k in ('elapsed_ns','cpu_ns','alloc','ag_copied','ag_compacted','no_group_work','groups','group_file_bytes'):
  old=[int(r['owner'][k]) for r in q]
  new=[int(r['combined'][k]) for r in q]
  ratios=[b/a for a,b in zip(old,new) if a]
  gate={'elapsed_ns':1.08,'cpu_ns':1.05}.get(k)
  losses=sum(b>a for a,b in zip(old,new))
  result[k]={'owner':median(old),'combined':median(new),
            'paired_ratio':median(ratios) if len(ratios)==len(q) else None,
            'owner_values':old,'combined_values':new,'wins':sum(b<a for a,b in zip(old,new)),
            'fails_gate':bool(gate and median(ratios)>gate and losses>=5)}
 out[shape]=result
print(json.dumps(out,indent=2,sort_keys=True))
