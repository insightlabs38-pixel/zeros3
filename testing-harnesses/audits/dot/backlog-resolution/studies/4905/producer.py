import pathlib,sys,json,struct,csv,hashlib,gzip,collections,numpy as np,zarr
root=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);dest.mkdir(parents=True,exist_ok=True);fixture=pathlib.Path(__file__).with_name('fixtures');sha=lambda b:hashlib.sha256(b).hexdigest();src=json.load(open('studies/4875/out/source.json'));m={x['file']:x for x in src['files']};oracle=(root/'oracle.csv').read_bytes();assert sha(oracle)==m['oracle.csv']['sourceSHA'];rows=list(csv.reader(oracle.decode().splitlines()))[1:];groups=collections.defaultdict(list);nulls=collections.defaultdict(list);sparse=[]
for r in rows:
 k=struct.unpack('>i',bytes.fromhex(r[1]))[0]
 for kind,value in zip(('float32','float16','sparse'),r[2:]):
  if value=='-':nulls[kind].append(k);continue
  p=bytes.fromhex(value)
  if kind=='sparse':
   dim,n,res=struct.unpack_from('>III',p);assert res==0 and len(p)==12+n*8;indices=np.frombuffer(p[12:12+n*4],dtype='>u4').astype('<u4');bits=np.frombuffer(p[12+n*4:],dtype='>u4').astype('<u4');sparse.append((k,dim,indices,bits.view('<f4')))
  else:
   dim,res=struct.unpack_from('>HH',p);assert res==0;width=4 if kind=='float32' else 2;b=np.frombuffer(p[4:],dtype=f'>u{width}').astype(f'<u{width}');groups[kind,dim].append((k,b.view(f'<f{width}')))
g=zarr.open_group(str(dest/'vectors.zarr'),mode='w',zarr_format=3);g.attrs.update(dict(source='pgvector 0.8.0 SQL send receipts',source_sha256=sha(oracle),logical_sparse='CSR; explicit per-row logical dimension; no dense materialization'))
arrays=[]
def put(name,a,chunks):
 a=np.ascontiguousarray(a);node=g.create_array(name,data=a,chunks=chunks,compressors=None,config={'write_empty_chunks':True});b=np.asarray(node[:]);assert a.dtype==b.dtype and a.shape==b.shape and a.tobytes()==b.tobytes();queries=[]
 for off,n in [(0,min(2,a.shape[0])),(a.shape[0]//2,min(3,a.shape[0]-a.shape[0]//2)),(0,a.shape[0])]:
  v=np.ascontiguousarray(a[off:off+n]);queries.append(dict(offset=off,count=n,sha=sha(v.tobytes())))
 arrays.append(dict(name=name,shape=list(a.shape),dtype=a.dtype.str,bytes=a.nbytes,sha=sha(a.tobytes()),queries=queries))
for (kind,dim),rows in sorted(groups.items()):
 ids=np.array([k for k,x in rows],dtype='<i4');a=np.stack([x for k,x in rows]);name=f'{kind}/d{dim}';put(name+'/ids',ids,(min(16,len(ids)),));put(name+'/values',a,(min(16,len(ids)),min(64,dim)))
for kind in ('float32','float16','sparse'):
 ids=np.array(nulls[kind],dtype='<i4');put(kind+'/null_ids',ids,(max(1,min(32,len(ids))),))
ids=np.array([s[0] for s in sparse],dtype='<i4');dims=np.array([s[1] for s in sparse],dtype='<u4');offsets=np.array([0]+list(np.cumsum([len(s[2]) for s in sparse],dtype=np.uint64)),dtype='<u8');idx=np.concatenate([s[2] for s in sparse]);values=np.concatenate([s[3] for s in sparse])
for name,x in [('ids',ids),('dimensions',dims),('offsets',offsets),('indices',idx),('values',values)]:put('sparse/'+name,x,(min(128,len(x)),))
files=[]
for f in sorted((dest/'vectors.zarr').rglob('*')):
 if not f.is_file():continue
 rel=f.relative_to(dest/'vectors.zarr').as_posix();b=f.read_bytes();gz=gzip.compress(b,mtime=0,compresslevel=4);archive=rel.replace('/','__')+'.gz';(fixture/archive).write_bytes(gz);files.append(dict(file=rel,sourceSHA=sha(b),sourceBytes=len(b),archive=archive,gzipSHA=sha(gz)))
print(json.dumps(dict(sourceSHA=sha(oracle),arrays=arrays,files=files),separators=(',',':')))
