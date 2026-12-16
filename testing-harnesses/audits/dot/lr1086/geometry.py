from collections import Counter
from pathlib import Path
from hashlib import sha256
import json,sys
import numpy as np
p=Path(sys.argv[1])
def blocks(b,k):return [(sha256(b[i:i+k]).digest(),len(b[i:i+k])) for i in range(0,len(b),k)]
for ext in ('parquet','vortex'):
 a=(p/f'base.{ext}').read_bytes()
 for x in ('update-single','update-scattered','append-tail'):
  b=(p/f'{x}.{ext}').read_bytes()
  q=min(len(a),len(b))
  diff=np.flatnonzero(np.frombuffer(a[:q],np.uint8)!=np.frombuffer(b[:q],np.uint8))
  prefix=int(diff[0]) if len(diff) else q
  totals={}
  for k in (4096,16384,65536):
   A=set(i[0] for i in blocks(a,k))
   B=blocks(b,k)
   totals[k]=sum(n for h,n in B if h in A)
  print(json.dumps(dict(format=ext,variant=x,base=len(a),current=len(b),prefix=prefix,
    equal_at_same_offset=q-len(diff),fixed_grid_reused=totals)))
