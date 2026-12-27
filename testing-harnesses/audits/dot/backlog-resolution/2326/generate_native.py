"""Pack the checked public EAGLE sample into a local uncompressed Zarr v3 fixture.
No upstream implementation code or data bytes are published with this script."""
from pathlib import Path
import gzip,pickletools,hashlib,json
import numpy as np
root=Path(__file__).parent
datafile=root/'external/tests/data/snapshot/eagle_snap_data.dat.gz'
receipt=next(x for x in json.loads((root/'manifest.json').read_text())['files'] if x['path']=='tests/data/snapshot/eagle_snap_data.dat.gz')
assert hashlib.sha256(datafile.read_bytes()).hexdigest()==receipt['sha256']
raw={};field=None
for op,arg,pos in pickletools.genops(gzip.decompress(datafile.read_bytes())):
 if op.name=='SHORT_BINUNICODE' and arg in ('ptype1_pos','ptype1_vel'):field=arg
 elif op.name=='BINBYTES' and field:
  assert len(arg)==(24000 if field=='ptype1_pos' else 12000);raw[field]=arg;field=None
out=root/'native-zarr';out.mkdir(exist_ok=True)
(out/'zarr.json').write_text(json.dumps(dict(zarr_format=3,node_type='group',attributes={})))
for field,name,dtype,kind in [('ptype1_pos','Coordinates','<f8','float64'),('ptype1_vel','Velocity','<f4','float32')]:
 a=np.frombuffer(raw[field],dtype=dtype).reshape(1000,3)
 d=out/name;d.mkdir(exist_ok=True)
 meta=dict(zarr_format=3,node_type='array',shape=[1000,3],data_type=kind,chunk_grid=dict(name='regular',configuration=dict(chunk_shape=[128,3])),chunk_key_encoding=dict(name='default',configuration=dict(separator='/')),fill_value=0.0,codecs=[dict(name='bytes',configuration=dict(endian='little'))],attributes={},storage_transformers=[])
 (d/'zarr.json').write_text(json.dumps(meta))
 for i in range(8):
  full=np.zeros((128,3),dtype=dtype);sel=a[i*128:min((i+1)*128,1000)];full[:len(sel)]=sel
  p=d/'c'/str(i)/'0';p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(full.tobytes())
receipts={str(p.relative_to(out)):hashlib.sha256(p.read_bytes()).hexdigest() for p in sorted(out.rglob('*')) if p.is_file()}
(root/'native-manifest.json').write_text(json.dumps(receipts,indent=2)+'\n')
print('native fixtures',len(receipts))
