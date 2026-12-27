import pathlib,json,hashlib,math,struct,base64,shutil,numpy as np,h5py,kerchunk.hdf,kerchunk.df,fsspec,zarr,pyarrow.parquet as pq
p=pathlib.Path(__file__).parent;src=p.parent/'2117'/'actual.h5';fix=json.loads((p.parent/'2117'/'fixture.json').read_text());assert hashlib.sha256(src.read_bytes()).hexdigest()==fix['source_sha256']
cat=kerchunk.hdf.SingleHdf5ToZarr(str(src),inline_threshold=512,error='raise').translate();refs=cat['refs'];(p/'mixed-catalog.json').write_text(json.dumps(cat,sort_keys=True,indent=2)+'\n')
root=p/'mixed-parquet'
if root.exists():shutil.rmtree(root)
kerchunk.df.refs_to_dataframe(cat,str(root),record_size=64)
try:
 g=zarr.open_group(fsspec.filesystem('reference',fo=str(root),remote_protocol='file').get_mapper(''),mode='r',zarr_format=2)
 for k,q in fix['arrays'].items():
  a=g[k];v=np.ascontiguousarray(a[...],dtype=a.dtype.newbyteorder('<'));assert hashlib.sha256(v.tobytes()).hexdigest()==q['sha256']
 print('actual mixed inline HDF5 parquet external four arrays exact')
except Exception as e:
 print('actual mixed external parquet read failed:',type(e).__name__,str(e))
 (p/'external-parquet-failure.txt').write_text(type(e).__name__+': '+str(e)+'\n')
g=zarr.open_group(fsspec.filesystem('reference',fo=cat,remote_protocol='file').get_mapper(''),mode='r',zarr_format=2)
for k,q in fix['arrays'].items():
 a=g[k];v=np.ascontiguousarray(a[...],dtype=a.dtype.newbyteorder('<'));assert hashlib.sha256(v.tobytes()).hexdigest()==q['sha256']
print('actual mixed inline external JSON four arrays exact')
def expected_row(v):
 if v is None:return (None,0,0,None)
 if isinstance(v,list):return (v[0],v[1] if len(v)==3 else 0,v[2] if len(v)==3 else 0,None)
 if isinstance(v,str):return (None,0,0,base64.b64decode(v[7:]) if v.startswith('base64:') else v.encode())
 raise ValueError(v)
rows=[]
for label,root,refs in [('mixed',root,refs)]+[(q.name,q,json.loads((p.parent/'2129'/'refs.json').read_text())['refs']) for q in sorted((p.parent/'2129').glob('parquet-*'))]:
 md=json.loads((root/'.zmetadata').read_text());record=md['record_size'];verified=inline=absent=0
 for f in sorted(root.rglob('refs.*.parq')):
  arr=str(f.parent.relative_to(root));m=md['metadata'][arr+'/.zarray'];grid=[math.ceil(x/y) for x,y in zip(m['shape'],m['chunks'])];num=math.prod(grid)
  part=int(f.name.split('.')[1]);table=pq.ParquetFile(f).read();assert len(table)==record;h=hashlib.sha256();count_inline=count_null=0
  def frame(x):
   if x is None:h.update(b'\x00');return
   if isinstance(x,str):x=x.encode()
   h.update(b'\x01'+struct.pack('<Q',len(x))+x)
  for i,row in enumerate(table.to_pylist()):
   k=part*record+i;key=None
   if k<num:
    tmp=k;coords=[]
    for n in reversed(grid):coords.append(tmp%n);tmp//=n
    assert tmp==0;key=arr+'/'+'.'.join(map(str,reversed(coords)))
   v=refs.get(key);want=expected_row(v)
   got=(row['path'],row['offset'],row['size'],row['raw'])
   assert got==want,(label,key,got,want)
   if got[3] is not None:count_inline+=1
   if got[0] is None and got[3] is None:count_null+=1
   frame(got[0]);h.update(struct.pack('<qq',got[1],got[2]));frame(got[3])
  verified+=len(table);inline+=count_inline;absent+=count_null
  rows.append({'label':label,'file':str(f),'rows':len(table),'sha256':hashlib.sha256(f.read_bytes()).hexdigest(),'row_sha256':h.hexdigest(),'inline':count_inline,'null':count_null})
 print(label,'all actual Parquet rows',verified,'inline',inline,'missing/pad',absent)
(p/'expected.json').write_text(json.dumps(rows,indent=2)+'\n')
