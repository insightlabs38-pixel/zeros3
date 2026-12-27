import json,hashlib
from pathlib import Path
import numpy as np,zarr
base=Path('/tmp/zs-resume/studies/2141');ref=json.loads((base/'fixture.json').read_text())['logical']
seen=set()
for p in sorted(base.glob('native-*')):
 direct=zarr.open_group(str(p),mode='r',use_consolidated=False)
 consolidated=zarr.open_group(str(p),mode='r',use_consolidated=True)
 assert set(direct.keys())==set(consolidated.keys())
 removed='nested' if 'nested' not in direct else 'nested/gzip-f' if 'gzip-f' not in direct['nested'] else ''
 for k,want in ref.items():
  if removed and (k==removed or k.startswith(removed+'/')):
   for g in (direct,consolidated):
    try:g[k]
    except KeyError:pass
    else:raise AssertionError((p,k,'still present'))
   continue
  for g in (direct,consolidated):
   a=np.asarray(g[k][...]);got=hashlib.sha256(a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes(order='C')).hexdigest();assert got==want,(p,k)
 if 'nested' in direct:
  nested=zarr.open_group(str(p/'nested'),mode='r',use_consolidated=True)
  assert set(nested.keys())==set(direct['nested'].keys())
 seen.add(removed);print(p.name,'actual external direct and consolidated exact',removed,flush=True)
assert seen=={'','nested/gzip-f','nested'}
