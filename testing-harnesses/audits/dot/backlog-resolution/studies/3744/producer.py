"""Real Go1.26/1.27 common source documents, deterministic reference MinHash bands."""
import hashlib,json,pathlib,re,struct,sys
import numpy as np
base=pathlib.Path(sys.argv[1])
roots=[base/'zs-go126-3572/go/src',base/'zs-dot.xdz0Ui/toolchain/go/src']
versions=[(r.parent/'VERSION').read_text().splitlines()[0] for r in roots]
assert versions==['go1.26.0','go1.27.0']
def sha(b):return hashlib.sha256(b).hexdigest()
def paths(r):
 return {p.relative_to(r).as_posix():p for p in r.rglob('*.go') if p.is_file() and not p.is_symlink() and 512<=p.stat().st_size<=65536}
a,b=map(paths,roots);offset=int(sys.argv[2]) if len(sys.argv)>2 else 0
limit=int(sys.argv[3]) if len(sys.argv)>3 else 1024
common=sorted(set(a)&set(b),key=lambda s:sha(s.encode()))[offset:offset+limit]
assert len(common)==limit
params=np.array([int.from_bytes(hashlib.sha256(b"minhash-a"+struct.pack("<I",i)).digest()[:8],"little")|1 for i in range(32)],dtype=np.uint64)
bias=np.array([int.from_bytes(hashlib.sha256(b"minhash-b"+struct.pack("<I",i)).digest()[:8],"little") for i in range(32)],dtype=np.uint64)
token=re.compile(rb"[A-Za-z_][A-Za-z_0-9]*|[0-9]+|[^\s]")
docs=[];cache={}
for ver,r,files in zip(versions,roots,[a,b]):
 for rel in common:
  data=files[rel].read_bytes();digest=sha(data)
  if digest not in cache:
   toks=token.findall(data);assert len(toks)>=5
   shingles={int.from_bytes(hashlib.blake2b(b"\0".join(toks[i:i+5]),digest_size=8).digest(),"little") for i in range(len(toks)-4)}
   assert shingles
   vals=np.array(list(shingles),dtype=np.uint64)
   sig=np.full(32,np.iinfo(np.uint64).max,dtype=np.uint64)
   for at in range(0,len(vals),4096):
    sig=np.minimum(sig,(vals[at:at+4096,None]*params[None,:]+bias[None,:]).min(axis=0))
   keys=[int.from_bytes(hashlib.blake2b(struct.pack("<4Q",*map(int,sig[i:i+4])),digest_size=8).digest(),"little") for i in range(0,32,4)]
   cache[digest]=(len(shingles),keys)
  count,keys=cache[digest]
  shard=int(sha(rel.encode())[:8],16)%8
  docs.append(dict(release=f"{ver}-shard{shard}",path=rel,sha256=digest,bytes=len(data),shingles=count,keys=keys))
print(json.dumps(dict(versions=versions,configuration={"tokens":"Go lexical approximation, 5-token shingles","signature":32,"bands":8,"rows":4,"hash":"BLAKE2b64 deterministic affine reference"},documents=docs),sort_keys=True,separators=(',',':')))
