from pathlib import Path
from collections import defaultdict
import json,sys
root=Path(sys.argv[1]); log=Path(sys.argv[2])
data=defaultdict(dict)
for x in map(json.loads,log.read_text().splitlines()):
 data[x['variant']][x['col']]=x
base=data['base'];a=(root/'base.vortex').read_bytes()
for name,m in data.items():
 assert len(m)==16
 b=(root/f'{name}.vortex').read_bytes()
 same=digest=prefix=aligned=size=0
 for c,x in m.items():
  y=base[c];same+=x['leaf']==y['leaf'];digest+=x['shas']==y['shas']
  assert len(x['leaf'])==len(y['leaf'])==1
  lo,hi=y['leaf'][0];lb,hb=x['leaf'][0]
  v,w=a[lo:hi],b[lb:hb];size+=len(v)
  matches=[v0==w0 for v0,w0 in zip(v,w)]
  prefix+=next((i for i,ok in enumerate(matches) if not ok),len(matches))
  aligned+=sum(matches)
 print(json.dumps(dict(variant=name,probes=len(m),same_bounds=same,whole_hash_matches=digest,source_leaf_bytes=size,relative_prefix=prefix,relative_equal=aligned)))
