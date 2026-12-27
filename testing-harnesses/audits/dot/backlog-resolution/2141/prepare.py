from pathlib import Path
import hashlib,json,shutil
import zarr,numpy as np
d=Path('/tmp/zs-resume/studies/2141');src=Path('/tmp/zs-resume/studies/2110/v2');out=d/'actual'
if out.exists():shutil.rmtree(out)
g=zarr.open_group(str(out),mode='w',zarr_format=2)
for name in ('nested','nested-prefix'):g.create_group(name)
for a,b in [('gzip-f','nested/gzip-f'),('raw-c','nested/raw-c'),('delta-filter','nested/opaque'),('zlib-f','nested-prefix/keep'),('half','keep')]:
 shutil.copytree(src/a,out/b)
zarr.consolidate_metadata(str(out/'nested'))
zarr.consolidate_metadata(str(out))
paths=('nested/gzip-f','nested/raw-c','nested-prefix/keep','keep')
def hasharr(g,k): return hashlib.sha256(np.asarray(g[k][...]).astype(np.asarray(g[k][...]).dtype.newbyteorder('<'),copy=False).tobytes(order='C')).hexdigest()
ref={}
for k in paths:
 a=hasharr(zarr.open_group(str(out),mode='r',use_consolidated=False),k)
 b=hasharr(zarr.open_group(str(out),mode='r',use_consolidated=True),k)
 assert a==b;ref[k]=a
files={str(p.relative_to(out)):hashlib.sha256(p.read_bytes()).hexdigest() for p in out.rglob('*') if p.is_file()}
(d/'fixture.json').write_text(json.dumps({'files':files,'logical':ref},indent=2))
print('actual zarr v2 nested and root consolidated',len(files),'files',ref)
for p in (out/'.zmetadata',out/'nested/.zmetadata'):
 print(str(p), sorted(json.loads(p.read_text())['metadata']))
