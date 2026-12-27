import pathlib,shutil,json,hashlib,numpy as np,zarr,numcodecs
p=pathlib.Path(__file__).parent; root=p/'v2'
if root.exists():shutil.rmtree(root)
shutil.copytree(p.parent/'2099/v2',root)
g=zarr.open_group(str(root),mode='a',zarr_format=2)
g.attrs['external_control']='group attributes'
g['raw-c'].attrs['units']='kelvin scaled'
g.create_array('scalar',data=np.array(12,dtype='>i4'),chunks=(),compressors=None,filters=None,fill_value=0)
g.create_array('empty',shape=(0,4),dtype='<i2',chunks=(2,2),compressors=None,filters=None,fill_value=0)
g.create_array('bool',data=np.array([[True,False],[False,True]]),chunks=(2,2),compressors=None,filters=None,fill_value=False)
g.create_array('complex',data=np.array([[1+2j,3+4j],[5-6j,-2-3j]],dtype='>c8'),chunks=(2,2),compressors=numcodecs.GZip(level=3),filters=None,fill_value=0j)
g.create_array('half',data=np.array([[1.5,-2.25],[3.5,0]],dtype='<f2'),chunks=(2,2),compressors=numcodecs.Zlib(level=3),filters=None,fill_value=0)
g.create_array('delta-filter',data=np.arange(64,dtype='<i4'),chunks=(16,),compressors=numcodecs.Zlib(level=3),filters=[numcodecs.Delta(dtype='<i4')],fill_value=0)
# Consolidation is intentionally present: ordinary element writes do not change metadata.
zarr.consolidate_metadata(str(root))
rows={}
support={'raw-c','gzip-f','zstd-c','zlib-f','sparse','scalar','empty','bool','complex','half'}
for path in sorted(root.rglob('.zarray')):
 name=path.parent.name; a=zarr.open_array(str(path.parent),mode='r'); v=np.array(a[...],copy=True)
 def raw(v):return np.ascontiguousarray(v,dtype=v.dtype.newbyteorder('<')).tobytes()
 b=raw(v);row={'metadata':json.loads(path.read_text()),'supported':name in support,'logical_sha256':hashlib.sha256(b).hexdigest(),'logical_bytes':len(b)}
 if name in support and v.ndim==3:
  sel=(slice(1,3),slice(2,4),slice(3,6));u=np.full((2,2,3),19,dtype=v.dtype);v[sel]=u;row['region']='1:3,2:4,3:6';row['update_hex']=raw(u).hex()
 elif name in support and v.ndim==0:
  v[...] = 7;row['region']='';row['update_hex']=raw(np.array(7,dtype=v.dtype)).hex()
 elif name in support and v.size:
  sel=tuple(slice(0,1) for _ in v.shape);u=np.full(tuple(1 for _ in v.shape),0 if v.dtype.kind=='b' else 1,dtype=v.dtype);v[sel]=u;row['region']=','.join('0:1' for _ in v.shape);row['update_hex']=raw(u).hex()
 row['updated_sha256']=hashlib.sha256(raw(v)).hexdigest();rows[name]=row
manifest={'arrays':rows,'files':[{'path':str(x.relative_to(root)),'bytes':x.stat().st_size,'sha256':hashlib.sha256(x.read_bytes()).hexdigest()} for x in sorted(root.rglob('*')) if x.is_file()],'zarr':zarr.__version__,'numcodecs':numcodecs.__version__}
(p/'fixture.json').write_text(json.dumps(manifest,indent=2)+'\n')
print('arrays',len(rows),'supported',len(support),'files',len(manifest['files']))
