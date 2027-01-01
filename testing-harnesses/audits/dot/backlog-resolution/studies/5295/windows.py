import hashlib,json,pathlib,random
import numpy as np,netCDF4 as nc
root=pathlib.Path(__file__).resolve().parents[1]
meta=json.loads((root/'5292/out/oracle.json').read_bytes())
types={1:'i1',2:'S1',3:'i2',4:'i4',5:'f4',6:'f8',7:'u1',8:'u2',9:'u4',10:'i8',11:'u8'}
rng=random.Random(5295);rows=[]
for f in meta:
 path=pathlib.Path('/tmp/zs-netcdf5292-originals')/f['file']
 if not path.exists():path=pathlib.Path('/tmp/zs-netcdf5292-produced')/f['file']
 with nc.Dataset(path) as d:
  d.set_auto_maskandscale(False);d.set_auto_chartostring(False)
  picks=[v['schema'] for v in f['variables'] if v['schema']['name'] in d.variables]
  # Every variable for ordinary fixtures, deterministic representative 24 for the unusually wide official test file.
  if len(picks)>24:picks=sorted(picks,key=lambda v:hashlib.sha256(v['name'].encode()).digest())[:24]
  for v in picks:
   shape=v['shape'];a=d.variables[v['name']]
   for j in range(6):
    if not shape:lo=[];hi=[]
    elif j==0:lo=[0]*len(shape);hi=[min(s,3) for s in shape]
    elif j==1:lo=[max(0,s-3) for s in shape];hi=shape
    else:
     lo=[rng.randrange(s) if s else 0 for s in shape];hi=[min(s,x+rng.randrange(1,7)) for s,x in zip(shape,lo)]
    if j==5 and shape:lo[-1]=hi[-1] # explicit empty selection
    b=np.asarray(a[tuple(slice(x,y) for x,y in zip(lo,hi))] if shape else a[()]).astype(np.dtype(types[v['type']]).newbyteorder('>'),copy=False).tobytes()
    rows.append(dict(file=f['file'],variable=v['name'],lo=lo,hi=hi,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
(root/'5295/out/windows.json').write_text(json.dumps(rows,indent=2)+'\n')
print('windows',len(rows),'files',len(set(r['file'] for r in rows)),'bytes',sum(r['bytes'] for r in rows),'empty',sum(r['bytes']==0 for r in rows))
