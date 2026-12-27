import pathlib,json,itertools,hashlib,tempfile,math,shutil
import numpy as np,zarr
d=pathlib.Path(__file__).parent
base=np.asarray(zarr.open_array('/tmp/zs-resume/studies/1937/data/t5-zstd-base',mode='r')[:]).ravel()
v=base[:64*8*8].reshape(64,8,8).copy()
sources=[]
for name,shape,shard,missing in [('dot-raw',(16,4,4),None,False),('dot-zstd',(16,4,4),None,False),('dot-shard',(8,2,2),(16,4,4),False),('dot-sparse',(16,4,4),None,True)]:
 x=v.copy()
 if missing:x[16:32,4:8,0:4]=0
 p=d/'data'/name
 zarr.create_array(store=str(p),data=x,chunks=shape,shards=shard,compressors=[] if name=='dot-raw' else [zarr.codecs.ZstdCodec(level=3)],serializer=zarr.codecs.BytesCodec(endian='little'),chunk_key_encoding={'name':'default','configuration':{'separator':'.'}},fill_value=0.,overwrite=True)
 assert np.asarray(zarr.open_array(str(p),mode='r')[:]).tobytes()==x.tobytes();sources.append((name,p,x))
def project(src,dst,lo,hi):
 m=json.loads((src/'zarr.json').read_text());s=m['shape'];g=m['chunk_grid']['configuration']['chunk_shape'];assert m['chunk_key_encoding']['configuration']['separator']=='.'
 if not all(0<=a<b<=z and a%k==0 and (b%k==0 or b==z) for a,b,z,k in zip(lo,hi,s,g)):raise ValueError("unaligned")
 m['shape']=[b-a for a,b in zip(lo,hi)];dst.mkdir();meta=(json.dumps(m,indent=2)+'\n').encode();(dst/'zarr.json').write_bytes(meta)
 entries=[];miss=0
 for q in itertools.product(*(range(math.ceil((b-a)/k))for a,b,k in zip(lo,hi,g))):
  o=tuple(a//k+i for a,k,i in zip(lo,g,q));aa='c.'+'.'.join(map(str,o));bb='c.'+'.'.join(map(str,q));p=src/aa
  if not p.exists():miss+=1;continue
  shutil.copyfile(p,dst/bb);v=p.read_bytes();assert v==(dst/bb).read_bytes();entries.append(dict(source=aa,target=bb,bytes=len(v),sha256=hashlib.sha256(v).hexdigest()))
 return meta,entries,miss
results=[]
for name,src,x in sources:
 for lo,hi in [([0,0,0],[32,8,8]),([16,4,0],[64,8,8]),([0,0,4],[64,8,8]),([16,4,0],[32,8,4])]:
  with tempfile.TemporaryDirectory()as tmp:
   dest=pathlib.Path(tmp)/'view';m,entries,miss=project(src,dest,lo,hi);a=np.asarray(zarr.open_array(str(dest),mode='r')[:]);b=x[tuple(slice(i,j)for i,j in zip(lo,hi))];assert a.shape==b.shape and a.tobytes()==b.tobytes()
   results.append(dict(name=name,source=str(src),lo=lo,hi=hi,shape=list(a.shape),selected=sum(e['bytes']for e in entries),missing=miss,metadata=m.decode(),entries=entries,logical_sha256=hashlib.sha256(a.tobytes()).hexdigest()))
   print(name,lo,hi,len(entries),miss,flush=True)
 with tempfile.TemporaryDirectory()as tmp:
  try:project(src,pathlib.Path(tmp)/'bad',[1,0,0],[64,8,8])
  except ValueError:pass
  else:raise AssertionError('unaligned accepted')
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
