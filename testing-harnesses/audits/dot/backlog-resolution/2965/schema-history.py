import pathlib,sys,shutil,tiledb,numpy as np,hashlib,json,struct
src=pathlib.Path(sys.argv[1]);p=pathlib.Path(sys.argv[2]);shutil.copytree(src,p)
cfg={'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2};ctx=tiledb.Ctx(tiledb.Config(cfg))
schema=next(f for f in (p/'__schema').iterdir() if f.is_file());start=int(schema.name.split('_')[2])
ts1=start+1000;ts2=start+2000;ts3=start+3000
def mutate(t,add=None,drop=None):
 e=tiledb.ArraySchemaEvolution(ctx=ctx);e.timestamp(t)
 if add:e.add_attribute(tiledb.Attr(name=add,dtype=np.int16,fill=np.int16(-12345),ctx=ctx))
 if drop:e.drop_attribute(drop)
 e.array_evolve(str(p))
def sha(b):return hashlib.sha256(b).hexdigest()
def read(t):
 with tiledb.open(str(p),'r',timestamp=t,ctx=ctx) as a:
  d=a[:];return {k:dict(shape=list(v.shape),dtype=str(v.dtype),sha=sha(v.tobytes()),prefix=np.asarray(v).ravel()[:8].tolist()) for k,v in d.items()}
before=read(start);mutate(ts1,add='q');afterAdd=read(ts1)
assert set(before)=={'v'} and set(afterAdd)=={'v','q'} and before['v']['sha']==afterAdd['v']['sha']
assert afterAdd['q']['prefix']==[-12345]*8
with tiledb.open(str(p),'w',timestamp=ts2,ctx=ctx) as a:
 v=np.arange(16,dtype=np.int16).reshape(4,4);q=v+100;a[0:4,0:4]={'v':v,'q':q}
afterWrite=read(ts2);assert afterWrite['q']['prefix'][:4]==[100,101,102,103]
mutate(ts3,drop='v');afterDrop=read(ts3)
assert set(afterDrop)=={'q'} and afterDrop['q']['sha']==afterWrite['q']['sha']
assert read(start)==before and read(ts1)==afterAdd and read(ts2)==afterWrite
schemas={f.name:[f.stat().st_size,sha(f.read_bytes())] for f in sorted((p/'__schema').iterdir()) if f.is_file()}
foot=[]
for f in sorted((p/'__fragments').glob('*/__fragment_metadata.tdb')):
 b=f.read_bytes();n=struct.unpack_from('<Q',b,len(b)-8)[0];off=len(b)-8-n;version,size=struct.unpack_from('<IQ',b,off);name=b[off+12:off+12+size].decode()
 assert version==22 and name in schemas
 # Current modern footer repeats name at end, independent check of exact extent.
 assert b[len(b)-8-size:len(b)-8].decode()==name and struct.unpack_from('<Q',b,len(b)-8-size-8)[0]==size
 foot.append(dict(fragment=f.parent.name,file_bytes=len(b),footer_bytes=n,schema=name,sha=sha(b),name_bytes=size))
print(json.dumps(dict(initial=start,add=ts1,write=ts2,drop=ts3,views={start:before,ts1:afterAdd,ts2:afterWrite,ts3:afterDrop},schemas=schemas,fragments=foot),indent=2))
