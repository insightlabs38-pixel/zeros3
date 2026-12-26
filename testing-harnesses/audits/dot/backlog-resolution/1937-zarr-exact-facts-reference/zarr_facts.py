import argparse,pathlib,json,struct,hashlib,gzip,math,time,collections
from fractions import Fraction
import numpy as np,pyarrow as pa,zarr,numcodecs
P=argparse.ArgumentParser();P.add_argument("source",type=pathlib.Path);P.add_argument("work",type=pathlib.Path);A=P.parse_args();A.work.mkdir(exist_ok=True,parents=True)
def source(n):
 p=A.source/(n+".safetensors");b=p.read_bytes();ln=struct.unpack_from("<Q",b)[0];h=json.loads(b[8:8+ln]);k=max((k for k,v in h.items() if k!="__metadata__" and v["dtype"]=="F32" and len(v["shape"])==2),key=lambda k:h[k]["data_offsets"][1]-h[k]["data_offsets"][0]);v=h[k];a,z=v["data_offsets"];x=np.frombuffer(b,dtype="<f4",count=(z-a)//4,offset=8+ln+a).reshape(v["shape"]).copy()
 return x,dict(file=p.name,sha256=hashlib.sha256(b).hexdigest(),tensor=k,shape=list(x.shape),tensor_sha256=hashlib.sha256(x.tobytes()).hexdigest())
def crc32c(b):
 # Reflected Castagnoli polynomial, independent from producer library.
 crc=0xffffffff
 for v in b:
  crc^=v
  for _ in range(8):crc=(crc>>1)^(0x82f63b78 if crc&1 else 0)
 return crc^0xffffffff
def decode(encoded,codecs,shape):
 n=4*math.prod(shape);b=encoded
 for c in reversed(codecs):
  name=c["name"];arg=c.get("configuration",{})
  if name=="gzip":b=gzip.decompress(b)
  elif name=="zstd":b=pa.Codec("zstd").decompress(b,n).to_pybytes()
  elif name=="bytes":
   assert arg["endian"] in ("little","big") and len(b)==n
   return np.frombuffer(b,dtype="<f4" if arg["endian"]=="little" else ">f4").reshape(shape)
  else:raise ValueError(name)
 raise ValueError("missing bytes codec")
def facts(x):
 bits=np.asarray(x,dtype="<f4").view("<u4").ravel();acc=0;nan=inf=0
 # Every finite float32 is integer times 2^-149; exact sum of squares
 # expressed as a nonnegative integer times 2^-298.
 for k in bits:
  k=int(k);e=(k>>23)&255;m=k&0x7fffff
  if e==255:
   if m:nan+=1
   else:inf+=1
   continue
  if e:m|=1<<23
  acc+=(m*m)<<(2*(e-1) if e else 0)
 finite=x[~np.isnan(x)];lo=float(finite.min()) if finite.size else None;hi=float(finite.max()) if finite.size else None
 return (lo,hi,nan,inf,acc,x.size)
def verify_exact_subset(x):
 y=np.asarray(x,dtype=np.float32).ravel()[:256];acc=facts(y)[4]
 want=sum((Fraction(*float(k).as_integer_ratio())**2 for k in y if np.isfinite(k)),Fraction(0))
 assert Fraction(acc,1<<298)==want
def identity(encoded,codecs,shape,valid,fill):
 ctx={"version":"float32-exact-facts-v1","dtype":"float32","codecs":codecs,"shape":shape,"valid":valid,"fill":fill if encoded is None else None}
 h=hashlib.sha256(json.dumps(ctx,sort_keys=True,separators=(",",":")).encode());h.update(b"\0missing" if encoded is None else b"\0present"+hashlib.sha256(encoded).digest());return h.digest()
def records(p):
 m=json.loads((p/"zarr.json").read_text());shape=tuple(m["shape"]);outer=tuple(m["chunk_grid"]["configuration"]["chunk_shape"]);codecs=m["codecs"]
 assert m["data_type"]=="float32" and m["chunk_key_encoding"]["configuration"]["separator"]=="/"
 sharded=codecs[0]["name"]=="sharding_indexed"
 if sharded:
  cfg=codecs[0]["configuration"];inner=tuple(cfg["chunk_shape"]);codec=cfg["codecs"];ratio=tuple(a//b for a,b in zip(outer,inner));cnt=math.prod(ratio);idxsz=16*cnt+4
  assert cfg["index_location"]=="end" and cfg["index_codecs"][0]["configuration"]["endian"]=="little" and cfg["index_codecs"][1]["name"]=="crc32c"
 else:inner=outer;codec=codecs
 for ix in np.ndindex(*(math.ceil(a/b) for a,b in zip(shape,outer))):
  file=p/"c"/"/".join(map(str,ix));body=file.read_bytes() if file.exists() else None
  if sharded:
   table=None
   if body is not None:
    assert len(body)>=idxsz;idx=body[-idxsz:-4];assert crc32c(idx)==struct.unpack("<I",body[-4:])[0]
    table=np.frombuffer(idx,dtype="<u8").reshape(*ratio,2)
   for j in np.ndindex(*ratio):
    start=tuple(i*a+k*b for i,a,k,b in zip(ix,outer,j,inner));valid=tuple(min(n-s,b) for n,s,b in zip(shape,start,inner))
    if min(valid)<=0:continue
    enc=None
    if table is not None:
     off,ln=map(int,table[j])
     if (off,ln)!=(2**64-1,2**64-1):
      assert off<=len(body)-idxsz and ln<=len(body)-idxsz-off;enc=body[off:off+ln]
    yield start,inner,valid,codec,m["fill_value"],enc
  else:
   start=tuple(i*a for i,a in zip(ix,outer));valid=tuple(min(n-s,b) for n,s,b in zip(shape,start,outer))
   yield start,inner,valid,codec,m["fill_value"],body
cache={};results=[];manifest=[]
def run(name,x,codec,endian="little",shard=False):
 p=A.work/name;chunks=(256,x.shape[1]);shards=(1024,x.shape[1]) if shard else None
 enc=[] if codec=="raw" else [zarr.codecs.ZstdCodec(level=3)] if codec=="zstd" else [zarr.codecs.GzipCodec(level=5)]
 z=zarr.create_array(store=str(p),data=x,chunks=chunks,shards=shards,compressors=enc,serializer=zarr.codecs.BytesCodec(endian=endian),fill_value=0.0,overwrite=True)
 oracle=np.asarray(zarr.open_array(str(p))[:]);assert np.array_equal(oracle.view("u4"),x.view("u4"))
 files=[f for f in p.rglob("*") if f.is_file()]
 manifest.append(dict(name=name,metadata_sha256=hashlib.sha256((p/"zarr.json").read_bytes()).hexdigest(),files=[dict(path=str(f.relative_to(p)),bytes=f.stat().st_size,sha256=hashlib.sha256(f.read_bytes()).hexdigest()) for f in sorted(files)]))
 hits=misses=nans=inf=absent=decode_bytes=potential=actual=groups=0
 begin=time.perf_counter()
 for start,shape,valid,codecs,fill,encoded in records(p):
  slices=tuple(slice(s,s+n) for s,n in zip(start,valid));actual_chunk=oracle[slices]
  key=identity(encoded,codecs,shape,valid,fill);groups+=1
  if encoded is None:absent+=1
  if key in cache:hits+=1;f=cache[key]
  else:
   misses+=1;v=np.full(shape,fill,dtype=np.float32) if encoded is None else decode(encoded,codecs,shape)
   v=np.asarray(v[tuple(slice(0,n) for n in valid)],dtype=np.float32);decode_bytes+=v.nbytes
   assert np.array_equal(v.view("u4"),actual_chunk.view("u4"))
   f=facts(v);cache[key]=f;verify_exact_subset(v)
  # Independent producer source chunk verification for every reused fact (not
  # included in any claimed production timing).
  expected=facts(actual_chunk);assert f==expected
  lo,hi,nn,ni,ss,count=f;nans+=nn;inf+=ni
  for low,high in [(-.05,.05),(-100,-1),(1,100),(-float("inf"),-1e6),(1e6,float("inf"))]:
   yes=bool(np.any((actual_chunk>=low)&(actual_chunk<=high)));may=lo is not None and lo<=high and hi>=low
   assert not yes or may;potential+=may;actual+=yes
  assert nn==int(np.isnan(actual_chunk).sum()) and ni==int(np.isinf(actual_chunk).sum())
  # Norm test: exact squared threshold represented in the same dyadic unit.
  if not ni:
   threshold=Fraction(1,1);decision=Fraction(ss,1<<298)>=threshold
   slow=float(np.linalg.norm(actual_chunk[np.isfinite(actual_chunk)].astype("f8"))**2)
   if abs(slow-1)>1e-9:assert decision==(slow>=1)
 row=dict(name=name,codec=codec,endian=endian,sharded=shard,groups=groups,hits=hits,misses=misses,absent=absent,decoded_miss_bytes=decode_bytes,all_valid_bytes=x.nbytes,query_potential=potential,query_actual=actual,nan=nans,inf=inf,physical_bytes=sum(f.stat().st_size for f in files),elapsed_with_independent_verify=time.perf_counter()-begin)
 results.append(row);print(json.dumps(row),flush=True)
t5,mt=source("t5");bert,mb=source("bert");llama,ml=source("llama")
run("t5-zstd-base",t5,"zstd")
v=t5.copy();v[100:104,0]+=np.float32(.25);v[5000:5100,1]*=np.float32(.5);v[8192:8448]=0
run("t5-zstd-edit",v,"zstd")
run("t5-shard-edit",v,"zstd",shard=True)
run("bert-gzip-big",bert,"gzip","big")
run("llama-raw",llama,"raw")
c=bert.copy();c[:256]=0;c[256,0]=np.nan;c[257,0]=np.inf;c[258,0]=-np.inf;c[259,0]=-0.0
run("bert-shard-control",c,"zstd",shard=True)
# Identical bytes under distinct type interpretation, valid edge and absent
# fill value must never reuse a cache identity.
z=b"\x00\x00\x80\x3f"*16;little=[{"name":"bytes","configuration":{"endian":"little"}}];big=[{"name":"bytes","configuration":{"endian":"big"}}]
assert identity(z,little,(4,4),(4,4),0)!=identity(z,big,(4,4),(4,4),0)
assert identity(z,little,(4,4),(4,4),0)!=identity(z,little,(4,4),(3,4),0)
assert identity(None,little,(4,4),(4,4),0)!=identity(None,little,(4,4),(4,4),1)
assert not np.array_equal(decode(z,little,(4,4)),decode(z,big,(4,4)))
(A.work.parent/"results.json").write_text(json.dumps(dict(zarr=zarr.__version__,numpy=np.__version__,numcodecs=numcodecs.__version__,sources=[mt,mb,ml],results=results),indent=2)+"\n")
(A.work.parent/"manifest.json").write_text(json.dumps(manifest,indent=2)+"\n")
