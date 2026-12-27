import pathlib,struct,json,hashlib,tempfile,itertools,math
import numpy as np,zarr
d=pathlib.Path(__file__).parent
sources=[pathlib.Path('/tmp/zs-resume/studies/1937/data/t5-shard-edit'),pathlib.Path('/tmp/zs-resume/studies/1937/data/bert-shard-control'),pathlib.Path('/tmp/zs-resume/studies/1998/data/t5-zstd-edit-multiaxis'),pathlib.Path('/tmp/zs-resume/studies/2001/data/dot-shard')]
U=(1<<64)-1
def crc(b):
 n=0xffffffff
 for v in b:
  n^=v
  for _ in range(8):n=(n>>1)^(0x82f63b78 if n&1 else 0)
 return n^0xffffffff
def key(x,sep):return 'c'+sep+sep.join(map(str,x))
def project(src,dst,lo,hi):
 m=json.loads((src/'zarr.json').read_text());shape=m['shape'];outer=m['chunk_grid']['configuration']['chunk_shape'];sep=m['chunk_key_encoding']['configuration']['separator'];c=m['codecs'];assert len(c)==1 and c[0]['name']=='sharding_indexed';c=c[0]['configuration'];inner=c['chunk_shape'];assert c['index_location']=='end' and c['index_codecs']==[{'name':'bytes','configuration':{'endian':'little'}},{'name':'crc32c'}]
 rank=len(shape);assert all(o%i==0 for o,i in zip(outer,inner));ratio=tuple(o//i for o,i in zip(outer,inner));slots=list(itertools.product(*(range(x)for x in ratio)));cnt=len(slots);ixsize=16*cnt+4
 if not all(0<=a<b<=z and a%i==0 and (b%i==0 or b==z)for a,b,z,i in zip(lo,hi,shape,inner)):raise ValueError('unaligned inner')
 dst.mkdir();m['shape']=list(b-a for a,b in zip(lo,hi));meta=(json.dumps(m,indent=2)+'\n').encode();(dst/'zarr.json').write_bytes(meta)
 cache={};missing=0;new_shards=[];named=0;indexbytes=0;source_reads=0
 def get(s):
  nonlocal source_reads
  if s not in cache:
   p=src/key(s,sep)
   if not p.exists():cache[s]=None
   else:
    b=p.read_bytes();source_reads+=len(b);assert len(b)>=ixsize;idx=b[-ixsize:-4];assert crc(idx)==struct.unpack('<I',b[-4:])[0];pairs=list(struct.iter_unpack('<QQ',idx));assert len(pairs)==cnt
    for o,n in pairs:assert (o==U and n==U)or(o<=len(b)-ixsize and n<=len(b)-ixsize-o)
    cache[s]=(b,pairs)
  return cache[s]
 for q in itertools.product(*(range(math.ceil(n/o))for n,o in zip(m['shape'],outer))):
  payload=bytearray();index=[];ranges=[]
  for j in slots:
   target=tuple(i*o+k*g for i,o,k,g in zip(q,outer,j,inner))
   if any(a>=z for a,z in zip(target,m['shape'])):index.append((U,U));continue
   ss=tuple((a+t)//g for a,t,g in zip(lo,target,inner));parent=tuple(i//r for i,r in zip(ss,ratio));local=tuple(i%r for i,r in zip(ss,ratio));z=get(parent);i=slots.index(local)
   if z is None or z[1][i]==(U,U):index.append((U,U));missing+=1;continue
   b,pairs=z;o,n=pairs[i];v=b[o:o+n];off=len(payload);index.append((off,n));payload.extend(v);named+=n;ranges.append(dict(source=key(parent,sep),offset=o,length=n,destination=off,sha256=hashlib.sha256(v).hexdigest()))
  if not ranges:continue
  idx=b''.join(struct.pack('<QQ',o,n)for o,n in index);idx+=struct.pack('<I',crc(idx));indexbytes+=len(idx);blob=bytes(payload)+idx;target=key(q,sep);p=dst/target;p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(blob);new_shards.append(dict(target=target,bytes=len(blob),sha256=hashlib.sha256(blob).hexdigest(),ranges=ranges,index=idx.hex()))
 return dict(metadata=meta.decode(),selected=named,index_bytes=indexbytes,missing=missing,source_reads=source_reads,shards=new_shards)
results=[];controls=[]
for src in sources:
 m=json.loads((src/'zarr.json').read_text());shape=m['shape'];g=m['codecs'][0]['configuration']['chunk_shape'];x=np.asarray(zarr.open_array(str(src),mode='r')[:]);outer=m['chunk_grid']['configuration']['chunk_shape']
 for axis in range(len(shape)):
  if shape[axis]<=g[axis] or g[axis]==outer[axis]:continue
  for mode in ('tail','interior'):
   lo=[0]*len(shape);lo[axis]=g[axis];hi=shape.copy()
   if mode=='interior':hi[axis]=min(shape[axis],g[axis]*3)
   if lo[axis]>=hi[axis]:continue
   with tempfile.TemporaryDirectory()as tmp:
    dst=pathlib.Path(tmp)/'view';r=project(src,dst,lo,hi);v=np.asarray(zarr.open_array(str(dst),mode='r')[:]);expected=x[tuple(slice(a,b)for a,b in zip(lo,hi))];assert v.shape==expected.shape and v.tobytes()==expected.tobytes()
    r.update(source=str(src),name=src.name,lo=lo,hi=hi,shape=list(v.shape),logical_sha256=hashlib.sha256(v.tobytes()).hexdigest());results.append(r);print(src.name,axis,mode,len(r['shards']),r['selected'],r['index_bytes'],r['missing'],flush=True)
 with tempfile.TemporaryDirectory()as tmp:
  lo=[0]*len(shape);lo[0]=1
  try:project(src,pathlib.Path(tmp)/'bad',lo,shape)
  except ValueError:controls.append(src.name)
  else:raise AssertionError('unaligned inner accepted')
(d/'results.json').write_text(json.dumps(dict(results=results,controls=controls),indent=2)+'\n')
