#!/usr/bin/env python3
"""Same real Arrow logical releases in Vortex and Parquet."""
from pathlib import Path
from hashlib import sha256
import json,sys
import numpy as np
import pyarrow as pa
import pyarrow.parquet as pq
import vortex as vx

base=Path(sys.argv[1])
base.mkdir(parents=True,exist_ok=True)
w=128
n=8192
rng=np.random.default_rng(621086)
arr=[rng.integers(-2048,2048,n+256,dtype=np.int32)+i for i in range(w)]
names=[f'feature_{i:03d}' for i in range(w)]
def emit(key,x,count):
 t=pa.Table.from_arrays([pa.array(a[:count]) for a in x],names)
 for ext in ('vortex','parquet'):
  p=base/f'{key}.{ext}'
  if ext=='vortex':
   vx.io.write(t,str(p)); back=vx.open(str(p)).to_arrow().read_all()
  else:
   pq.write_table(t,p,compression='zstd',row_group_size=2048)
   back=pq.read_table(p)
  assert back.equals(t),(key,ext)
  b=p.read_bytes()
  print(json.dumps(dict(variant=key,format=ext,size=len(b),sha256=sha256(b).hexdigest(),rows=count)))
emit('base',arr,n)
single=arr.copy()
single[65]=single[65].copy()
single[65][1024:1152]+=1
emit('update-single',single,n)
wide=[a.copy() for a in arr]
for i,a in enumerate(wide):
 a[1024+i:1028+i]+=1
emit('update-scattered',wide,n)
emit('append-tail',arr,n+256)
