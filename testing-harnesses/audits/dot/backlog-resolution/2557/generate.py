import pathlib,json,hashlib,numpy as np,tensorstore as ts,struct,shutil,random
from scipy.io import netcdf_file
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-2557');d.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
air=pathlib.Path('/tmp/zs-resume/studies/2093/air_temperature.nc');assert sha(air.read_bytes())=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(air,'r',mmap=False) as f:a=np.ascontiguousarray(f.variables['air'].data[:65],dtype='<i2')
sift=pathlib.Path('/tmp/zs-resume/studies/2337/fixtures/base.bin').read_bytes();assert sha(sift)=='14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72'
b=np.frombuffer(sift,dtype='<f4').reshape(-1,128)[:513].copy()
codecs=[('raw',dict(type='raw')),('gzip',dict(type='gzip',level=3)),('zlib',dict(type='gzip',level=3,useZlib=True)),('bzip2',dict(type='bzip2',blockSize=5)),('xz',dict(type='xz',preset=3)),('zstd',dict(type='zstd',level=3)),('blosc',dict(type='blosc',cname='blosclz',clevel=5,shuffle=1))]
families=[(name,a,(17,10,13),codec,False)for name,codec in codecs]
families += [('sparse-zstd',a,(17,10,13),dict(type='zstd',level=3),True),('sift-edge',b,(127,31),dict(type='blosc',cname='lz4',clevel=5,shuffle=2),False)]
rows=[]
for name,arr,ch,c,sp in families:
 path=d/(name+'-work');q=ts.open(dict(driver='n5',kvstore=dict(driver='file',path=str(path)+'/'),metadata=dict(dimensions=list(arr.shape),blockSize=list(ch),dataType=str(arr.dtype),compression=c),create=True,delete_existing=True)).result()
 if sp:
  expect=np.zeros_like(arr)
  box=(slice(1,6),slice(2,8),slice(3,11));q[box].write(arr[box]).result();expect[box]=arr[box]
  q[64:65,24:25,52:53].write(arr[64:65,24:25,52:53]).result();expect[64:65,24:25,52:53]=arr[64:65,24:25,52:53]
 else:q.write(arr).result();expect=arr.copy()
 prev={}
 for k in range(2):
  if k:
   box=tuple(slice(1,min(s,4))for s in arr.shape)
   q[box].write(np.full(tuple(x.stop-x.start for x in box),17,dtype=arr.dtype)).result();expect[box]=17
   pt=tuple(s//2 for s in arr.shape);q[pt].write(np.array(23,dtype=arr.dtype)).result();expect[pt]=23
  r=ts.open(dict(driver='n5',kvstore=dict(driver='file',path=str(path)+'/'))).result();actual=r.read().result();assert np.array_equal(actual,expect)
  files={};geo=set()
  for f in sorted(path.rglob('*')):
   if not f.is_file():continue
   z=f.read_bytes();rel=f.relative_to(path).as_posix();files[rel]=dict(sha=sha(z),bytes=len(z))
   if rel!='attributes.json':
    mode,rank=struct.unpack_from('>HH',z);sh=struct.unpack_from('>'+'I'*rank,z,4);geo.add((mode,sh))
  curr=d/f'{name}-{k}';shutil.copytree(path,curr)
  queries=[];shape=arr.shape
  qs=[('full',tuple(slice(0,n)for n in shape)),('point',tuple(slice(n//2,n//2+1)for n in shape)),('edge',tuple(slice(max(0,n-3),n)for n in shape)),('stepped',tuple(slice(1,n,3)for n in shape))]
  rng=random.Random(2557)
  for _ in range(6):qs.append(('window',tuple(slice(lo,min(n,lo+max(1,n//5)))for n in shape for lo in [rng.randrange(n)])))
  for kind,sel in qs:
   ans=r[sel].read().result();assert np.array_equal(ans,expect[sel]);queries.append(dict(kind=kind,region=','.join(f'{x.start}:{x.stop}:{x.step or 1}'for x in sel),sha=sha(np.ascontiguousarray(ans).tobytes()),shape=list(ans.shape)))
  changed=[n for n,x in files.items()if prev.get(n)!=x];print(name,k,'files',len(files),'bytes',sum(x['bytes']for x in files.values()),'changed',len(changed),sum(files[n]['bytes']for n in changed),'shapes',geo)
  rows.append(dict(name=name,stage=k,path=str(curr),files=files,queries=queries,logicalSHA=sha(np.ascontiguousarray(actual).tobytes()),shape=list(shape),dtype=str(actual.dtype),geometry=[list(g)for g in sorted(geo)]))
  prev=files
(p/'fixtures.json').write_text(json.dumps(rows,indent=1)+'\n')
print('actual source stages',len(rows),'queries',sum(len(r['queries'])for r in rows))
