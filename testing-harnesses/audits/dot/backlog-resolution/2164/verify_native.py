from pathlib import Path
import hashlib,json,zarr,numpy as np
d=Path('/tmp/zs-resume/studies/2164');fx=json.loads((d/'fixture.json').read_text())['arrays']
for name,q in fx.items():
 for p in d.glob('native-'+name+'-*'):
  a=zarr.open_array(str(p),mode='r');assert list(a.shape)==q['nextshape']
  for r in q['regions']:
   sel=tuple(slice(*map(int,x.split(':'))) for x in r['region'].split(','))
   got=hashlib.sha256(np.ascontiguousarray(a[sel],dtype='<i2').tobytes()).hexdigest();assert got==r['sha256'],(p,r)
  if name!='huge':assert hashlib.sha256(np.ascontiguousarray(a[...],dtype='<i2').tobytes()).hexdigest()==q['new_sha']
  print('actual external sparse sharded growth exact',p.name,flush=True)
