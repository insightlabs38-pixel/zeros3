import pathlib,hashlib,json,struct,blosc2,pyarrow as pa,pyarrow.parquet as pq,shutil
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2b2514');d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
root=pathlib.Path('/tmp/zs-base235/zeros3.go')
assert sha(root.read_bytes())=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
rows=[json.loads(l) for l in pathlib.Path('/workspace/scratch/59970b1bf780/zs-prom2373/20kseries.json').read_text().splitlines()]
assert len(rows)==20000
pqt=p.parent/'2494/data/zstd-v1-4k.parquet';assert sha(pqt.read_bytes())=='6cf92b4075f73ba9dc80eb168e390db1155f1b46861033451d03984300269500'
table=pq.read_table(pqt)
source=[dict(line=i,text=x) for i,x in enumerate(root.read_text().splitlines()[75000:115000],75000)]
out=[]
for name,records,serde,batch,per,codec in [('labels-lz4',rows,'msgpack',257,19,blosc2.Codec.LZ4),('go-zstd',source,'msgpack',512,32,blosc2.Codec.ZSTD),('parquet-arrow',table,'arrow',256,16,blosc2.Codec.ZSTD)]:
 old=d/(name+'.b2');new=d/(name+'-changed.b2')
 for path in (old,new):path.unlink(missing_ok=True)
 args=dict(items_per_block=per,serializer=serde,urlpath=str(old),mode='w',cparams=blosc2.CParams(codec=codec,clevel=3,typesize=1,nthreads=1,use_dict=False,filters=[blosc2.Filter.NOFILTER]*6))
 a=blosc2.BatchArray(**args)
 plain=records.to_pylist() if serde=='arrow' else records
 for i in range(0,len(plain),batch):a.append(pa.array(records.slice(i,batch).to_pylist(),type=pa.struct(list(records.schema))) if serde=='arrow' else records[i:i+batch])
 del a;shutil.copyfile(old,new)
 a=blosc2.open(str(new),mode='a')
 updated=list(plain);indices=[47,len(plain)//2+5,len(plain)-3]
 for i in indices:updated[i]=plain[i-1]
 for j in sorted({i//batch for i in indices}):
  val=updated[j*batch:(j+1)*batch]
  a[j]=pa.array(val,type=pa.struct(list(records.schema))) if serde=='arrow' else val
 del a
 def verify(path,expected):
  x=blosc2.open(str(path),mode='r');r=path.read_bytes();h=struct.unpack_from('>I',r,11)[0];end=h+struct.unpack_from('>Q',r,39)[0];z=struct.unpack_from('<I',r,end+12)[0];idx=blosc2.decompress2(r[end:end+z]);offs=struct.unpack('<'+'Q'*(len(idx)//8),idx);chunks=[]
  for j,o in enumerate(offs):
   v=x[j];v=v.to_pylist() if hasattr(v,'to_pylist') else list(v)
   if serde=='arrow' and v and not isinstance(v[0],dict):v=v.to_pylist()
   assert v==expected[j*batch:(j+1)*batch],(name,j,type(v),str(v[:1])[:200])
   st=h+o;n=struct.unpack_from('<I',r,st+12)[0];ch=r[st:st+n];assert ch==x.schunk.get_chunk(j) and ch[0]==6 and ch[30]&1
   chunks.append((sha(ch),n))
  return dict(path=str(path),sha=sha(r),bytes=len(r),logical=sha(json.dumps(expected,separators=(',',':'),sort_keys=True).encode()),chunks=chunks)
 aa=verify(old,plain);bb=verify(new,updated)
 a=set(c[0] for c in aa['chunks']);delta=sum(c[1] for c in bb['chunks'] if c[0] not in a)
 print(name,len(plain),aa['bytes'],bb['bytes'],'chunks',len(aa['chunks']),'new logical chunks',delta,flush=True)
 out.append(dict(name=name,old=aa,new=bb,rows=len(plain),batch=batch,per=per,codec=str(codec),serializer=serde,edits=indices))
(p/'fresh.json').write_text(json.dumps(out,separators=(',',':'))+'\n')
