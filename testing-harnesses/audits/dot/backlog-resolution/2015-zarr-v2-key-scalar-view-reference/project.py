import pathlib,json,hashlib,itertools,math,tempfile,shutil
import zarr,numpy as np
d=pathlib.Path(__file__).parent;v=np.asarray(zarr.open_array('/tmp/zs-resume/studies/1937/data/t5-zstd-base',mode='r')[:]).ravel()[:4096].reshape(64,8,8).copy();v[16:32,4:8,0:4]=0;res=[]
for sep in ['.','/']:
 p=d/'data'/('v2-dot'if sep=='.'else'v2-slash');zarr.create_array(str(p),data=v,chunks=(16,4,4),compressors=[zarr.codecs.ZstdCodec(level=3)],chunk_key_encoding={'name':'v2','configuration':{'separator':sep}},fill_value=0.,overwrite=True);a=zarr.open_array(str(p),mode='r');assert np.asarray(a[:]).tobytes()==v.tobytes()
 for lo,hi in [([0,0,0],[64,8,8]),([16,4,0],[64,8,8]),([16,4,0],[32,8,4]),([0,0,4],[64,8,8])]:
  with tempfile.TemporaryDirectory()as tmp:
   dst=pathlib.Path(tmp)/'view';dst.mkdir();m=json.loads((p/'zarr.json').read_text());m['shape']=[b-a for a,b in zip(lo,hi)];(dst/'zarr.json').write_text(json.dumps(m));entries=[];missing=0;g=(16,4,4)
   for q in itertools.product(*(range((b-a)//k)for a,b,k in zip(lo,hi,g))):
    ix=tuple(a//k+i for a,k,i in zip(lo,g,q));s=sep.join(map(str,ix));t=sep.join(map(str,q));src=p/s;tar=dst/t
    if not src.exists():missing+=1;continue
    tar.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(src,tar);b=src.read_bytes();assert tar.read_bytes()==b;entries.append(dict(source=s,target=t,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
   x=np.asarray(zarr.open_array(str(dst),mode='r')[:]);y=v[tuple(slice(a,b)for a,b in zip(lo,hi))];assert x.tobytes()==y.tobytes();res.append(dict(name=p.name,lo=lo,hi=hi,shape=list(x.shape),missing=missing,entries=entries,logical_sha256=hashlib.sha256(x.tobytes()).hexdigest()));print(p.name,lo,hi,len(entries),missing)
for mode,k in [('default','c'),('v2','0')]:
 for filled in [False,True]:
  p=d/'data'/f'scalar-{mode}-{int(filled)}';a=zarr.create_array(str(p),shape=(),dtype='float32',chunks=(),compressors=[zarr.codecs.ZstdCodec(level=3)],chunk_key_encoding={'name':mode,'configuration':{'separator':'.'}},fill_value=0.,overwrite=True)
  if filled:a[()]=v.ravel()[0]
  got=np.asarray(a[()]);expected=np.asarray(v.ravel()[0]if filled else 0.,dtype='float32');assert got.tobytes()==expected.tobytes()
  with tempfile.TemporaryDirectory()as tmp:
   dst=pathlib.Path(tmp)/'view';dst.mkdir();shutil.copyfile(p/'zarr.json',dst/'zarr.json');entries=[]
   if (p/k).exists():shutil.copyfile(p/k,dst/k);b=(p/k).read_bytes();entries.append(dict(source=k,target=k,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
   q=np.asarray(zarr.open_array(str(dst),mode='r')[()]);assert q.tobytes()==expected.tobytes();res.append(dict(name=p.name,shape=[],missing=1-len(entries),entries=entries,logical_sha256=hashlib.sha256(q.tobytes()).hexdigest()));print(p.name,len(entries))
(d/'results.json').write_text(json.dumps(res,indent=2)+'\n')
