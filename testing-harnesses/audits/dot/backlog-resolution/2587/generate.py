import pathlib,json,hashlib,struct,numpy as np,blosc2
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2nd-special2587');d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
def offsets(path):
 b=path.read_bytes();h=struct.unpack_from('>i',b,11)[0];data=struct.unpack_from('>q',b,39)[0];i=h+data;tr=struct.unpack_from('>I',b,len(b)-22)[0]
 if b[26]==1:i=h
 if i==len(b)-tr:return [],b
 n=struct.unpack_from('<I',b,i+12)[0];assert i+n==len(b)-tr
 raw=blosc2.decompress2(b[i:i+n]);return list(struct.unpack('<'+'Q'*(len(raw)//8),raw)),b
def files(path,sparse):
 if not sparse:
  b=path.read_bytes();return {path.name:dict(sha=sha(b),bytes=len(b))}
 return {x.relative_to(path).as_posix():dict(sha=sha(x.read_bytes()),bytes=x.stat().st_size)for x in sorted(path.rglob('*')) if x.is_file()}
rows=[]
for dt in ['<f4','<f8','>f4','>f8']:
 for sparse in [False,True]:
  name='nan-'+dt.replace('<','le').replace('>','be')+('-sframe' if sparse else '-cframe');path=d/name
  a=blosc2.nans((17,11,9),dtype=dt,chunks=(8,6,5),blocks=(4,3,5),cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,clevel=3,nthreads=1),storage=blosc2.Storage(urlpath=str(path),mode='w',contiguous=not sparse))
  for stage in [0,1]:
   if stage==1:a[0:8,0:6,0:5]=np.arange(8*6*5,dtype=np.dtype(dt)).reshape(8,6,5)
   y=blosc2.open(str(path),mode='r');actual=y[...];whole=actual.tobytes();dtactual=actual.dtype
   meta=path/'chunks.b2frame' if sparse else path
   off,b=offsets(meta);counts={hex(t):off.count(t)for t in set(off)if t>=1<<63}
   qs=[]
   for sel in [(slice(0,17),slice(0,11),slice(0,9)),(slice(16,17),slice(10,11),slice(8,9)),(slice(1,17,3),slice(2,11,2),slice(0,9,3)),(slice(0,8),slice(0,6),slice(0,5))]:
    v=y[sel];can=np.ascontiguousarray(v,dtype=np.dtype(dt).newbyteorder('<'));qs.append(dict(region=','.join(f'{x.start}:{x.stop}:{x.step or 1}'for x in sel),sha=sha(can.tobytes()),rawSHA=sha(v.tobytes()),shape=list(v.shape)))
   dst=d/(name+f'-{stage}');import shutil
   if sparse:shutil.copytree(path,dst)
   else:shutil.copy2(path,dst)
   print(name,stage,'dtype',dtactual,'virtual',counts,'physical',sum(t<1<<63 for t in off),'actual NaNs',int(np.count_nonzero(np.isnan(actual))),'edge raw',actual[-1:,-1:,-1:].tobytes().hex(),'framebytes',len(b))
   rows.append(dict(name=name,stage=stage,path=str(dst),sparse=sparse,dtype=dt,shape=list(actual.shape),files=files(dst,sparse),offsets=off,queries=qs,edgeRaw=actual[-1:,-1:,-1:].tobytes().hex()))
  del a,y
# Actual uninitialized frame: only defined source cells are read. Never inspect uninitialized memory contents.
for sparse in [False,True]:
 name='uninit-'+('sframe' if sparse else 'cframe');path=d/name
 a=blosc2.uninit((17,11,9),dtype='<f4',chunks=(8,6,5),blocks=(4,3,5),cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,clevel=3,nthreads=1),storage=blosc2.Storage(urlpath=str(path),mode='w',contiguous=not sparse))
 val=np.arange(8*6*5,dtype='<f4').reshape(8,6,5);a[:8,:6,:5]=val
 y=blosc2.open(str(path),mode='r');got=y[:8,:6,:5];assert np.array_equal(got,val)
 meta=path/'chunks.b2frame' if sparse else path;off,b=offsets(meta)
 qs=[dict(region='0:8,0:6,0:5',sha=sha(got.tobytes()),rawSHA=sha(got.tobytes()),shape=list(got.shape))]
 print(name,'virtual',{hex(t):off.count(t)for t in set(off)if t>=1<<63},'defined physical',sum(t<1<<63 for t in off),'defined SHA',qs[0]['sha'])
 rows.append(dict(name=name,stage=0,path=str(path),sparse=sparse,dtype='<f4',shape=[17,11,9],files=files(path,sparse),offsets=off,queries=qs,uninitRegion='16:17,10:11,8:9'))
(p/'fixtures.json').write_text(json.dumps(rows,indent=1)+'\n')
