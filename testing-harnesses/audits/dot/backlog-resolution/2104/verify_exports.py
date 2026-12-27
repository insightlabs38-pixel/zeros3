from pathlib import Path
import json,hashlib,numpy as np,zarr
d=Path(__file__).parent;fixture=json.loads((d/'fixture.json').read_text())
rows=[]
for arm in ['false','true']:
 root=d/('restored-'+arm);g=zarr.open_group(str(root),mode='r',zarr_format=2)
 assert set(n for n,_ in g.arrays())==set(fixture['arrays'])
 for name,want in fixture['arrays'].items():
  a=g[name];v=a[...];raw=np.ascontiguousarray(v,dtype=v.dtype.newbyteorder('<')).tobytes()
  digest=hashlib.sha256(raw).hexdigest()
  assert list(a.shape)==want['shape'] and len(raw)==want['bytes'] and digest==want['sha256'],(arm,name,digest,want)
  rows.append({'arm':arm,'array':name,'sha256':digest,'bytes':len(raw)})
print('external zarr verified',len(rows),'arrays and both native direct import variants')
(d/'export-results.json').write_text(json.dumps(rows,indent=2)+'\n')
