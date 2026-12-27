import pathlib,json,hashlib,struct,itertools,math,tempfile,shutil
import numpy as np,zarr
d=pathlib.Path(__file__).parent
outer=(1024,32);inner=(256,32);ratio=(4,1);cnt=4;idxsize=68;U=(1<<64)-1
def crc(b):
 n=0xffffffff
 for v in b:
  n^=v
  for _ in range(8):n=(n>>1)^(0x82f63b78 if n&1 else 0)
 return n^0xffffffff
def read(p):
 if not p.exists():return None,[(U,U)]*cnt
 b=p.read_bytes();assert len(b)>=idxsize;idx=b[-idxsize:-4];assert crc(idx)==struct.unpack('<I',b[-4:])[0];pairs=list(struct.iter_unpack('<QQ',idx))
 for o,n in pairs:assert (o==U and n==U)or (o<=len(b)-idxsize and n<=len(b)-idxsize-o)
 return b,pairs
src=pathlib.Path('/tmp/zs-resume/studies/1937/data')
bases=[]
for n in ['t5-zstd-base','t5-zstd-edit']:
 x=np.asarray(zarr.open_array(str(src/n),mode='r')[:]);p=d/'data'/n
 zarr.create_array(store=str(p),data=x,chunks=inner,shards=outer,compressors=[zarr.codecs.ZstdCodec(level=3)],serializer=zarr.codecs.BytesCodec(endian='little'),fill_value=0.0,overwrite=True)
 v=np.asarray(zarr.open_array(str(p),mode='r')[:]);assert v.tobytes()==x.tobytes();bases.append((p,x))
(a,x),(b,y)=bases;assert x.shape==y.shape;metaA=(a/'zarr.json').read_bytes();metaB=(b/'zarr.json').read_bytes();assert metaA==metaB
changed=[];unchanged=0;whole_bytes=source_bytes=metadata=oldreused=changed_slots=0;allslots=0
with tempfile.TemporaryDirectory()as tmp:
 out=pathlib.Path(tmp)/'view';shutil.copytree(a,out)
 for q in itertools.product(*(range(math.ceil(n/o))for n,o in zip(x.shape,outer))):
  k='c/'+'/'.join(map(str,q));old,oi=read(a/k);new,ni=read(b/k)
  if old==new:unchanged+=1;continue
  if new is None:
   (out/k).unlink();changed.append(dict(path=k,delete=True));continue
  whole_bytes+=len(new);body=bytearray(len(new));covered=[];plan=[]
  for i,(off,n)in enumerate(ni):
   oo,on=oi[i];allslots+=1
   if off==U:
    if oo!=U:changed_slots+=1
    continue
   v=new[off:off+n]
   if oo!=U and on==n and old[oo:oo+on]==v:where='old';sx=oo;oldreused+=n
   else:where='new';sx=off;source_bytes+=n;changed_slots+=1
   body[off:off+n]=v;covered.append((off,off+n));plan.append(dict(slot=i,source=where,offset=sx,length=n,destination=off,sha256=hashlib.sha256(v).hexdigest()))
  covered.sort();end=0;literal=[]
  for lo,hi in covered:
   assert lo>=end
   if lo>end:body[end:lo]=new[end:lo];literal.append((end,new[end:lo].hex()));metadata+=lo-end
   end=hi
  if end<len(new):body[end:]=new[end:];literal.append((end,new[end:].hex()));metadata+=len(new)-end
  assert bytes(body)==new
  p=out/k;p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(body)
  changed.append(dict(path=k,bytes=len(new),sha256=hashlib.sha256(new).hexdigest(),plan=plan,literal=literal))
 got=np.asarray(zarr.open_array(str(out),mode='r')[:]);assert got.tobytes()==y.tobytes()
 for p in b.rglob('*'):
  if p.is_file():assert (out/p.relative_to(b)).read_bytes()==p.read_bytes()
 result=dict(shape=list(y.shape),unchanged_shards=unchanged,changed_shards=len(changed),selected_slots=allslots,changed_slots=changed_slots,whole_changed_bytes=whole_bytes,new_payload_bytes=source_bytes,reused_old_payload_bytes=oldreused,literal_bytes=metadata,logical_sha256=hashlib.sha256(y.tobytes()).hexdigest(),changed=changed)
 (d/'results.json').write_text(json.dumps(result,indent=2)+'\n');print({k:v for k,v in result.items()if k!='changed'})
