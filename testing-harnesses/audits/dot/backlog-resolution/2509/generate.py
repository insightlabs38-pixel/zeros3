import blosc2,struct,json,hashlib,pathlib,random,shutil,time,collections,msgpack,zstandard,statistics,os
p=pathlib.Path(__file__).parent
root=pathlib.Path('/workspace/scratch/59970b1bf780')
data=root/'zs-b2b2509'; data.mkdir(exist_ok=True)
source=root/'zs-prom2373/20kseries.json'
sha=lambda x:hashlib.sha256(x).hexdigest()
rows=[json.loads(l) for l in source.read_text().splitlines()]
assert len(rows)==20000 and sha(source.read_bytes())=='87d2636962fe2b4de398ef920f737151876502cca8110be788d642560cbbd7c4'
logical=lambda x:sha(json.dumps(x,separators=(',',':'),sort_keys=True).encode())
cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,clevel=3,typesize=1,nthreads=1,use_dict=False,filters=[blosc2.Filter.NOFILTER]*6)
rng=random.Random(2509);samples=sorted({0,1,127,128,9999,19999,*rng.sample(range(len(rows)),122)})
edits={27:rows[27+1],9999:rows[10000],19999:rows[19998]}
changed=list(rows)
for i,v in edits.items():changed[i]=v
decoder=zstandard.ZstdDecompressor()
def inspect(path,per,expected):
 a=blosc2.open(str(path),mode='r');s=a.schunk;f=path.read_bytes()
 h=struct.unpack_from('>I',f,11)[0];n=struct.unpack_from('>Q',f,39)[0];end=h+n
 ci=struct.unpack_from('<I',f,end+12)[0];idx=blosc2.decompress2(f[end:end+ci]);offs=struct.unpack('<'+'Q'*(len(idx)//8),idx);assert len(offs)==s.nchunks
 assert len(set(offs))==len(offs)
 info=[];total=collections.Counter();queries=[]
 for j,off in enumerate(offs):
  assert off>>63==0;x=h+off;cb=struct.unpack_from('<I',f,x+12)[0];ch=f[x:x+cb]
  assert ch==s.get_chunk(j) and x+cb<=end
  nplain,bs,nwire=struct.unpack_from('<III',ch,4);assert nwire==cb
  if per:
   assert ch[0]==6 and ch[30]&1 and bs==(min(128,len(expected)-128*j)+per-1)//per,(ch[:32].hex(),bs)
   starts=struct.unpack_from('<'+'I'*bs,ch,32);assert min(starts)==32+4*bs
   order=sorted(starts);ends=dict(zip(order,order[1:]+[cb]));block=[]
   for k,st in enumerate(starts):
    z=struct.unpack_from('<I',ch,st)[0];payload=ch[st+4:ends[st]]
    plain=decoder.decompress(payload,max_output_size=z) if payload[:4]==b'\x28\xb5\x2f\xfd' else payload
    assert len(plain)==z and plain==s.get_vlblock(j,k)
    obj=msgpack.unpackb(plain,raw=False)
    assert obj==expected[128*j+per*k:min(128*j+128,128*j+per*(k+1))]
    block.append((sha(ch[st:ends[st]]),ends[st]-st));total['decodedBlocks']+=1
   assert list(a[j])==expected[128*j:128*(j+1)]
   for i in samples:
    if i//128==j: queries.append([i,cb,32+bs*4+block[(i%128)//per][1],block[(i%128)//per][1]])
  else:
   assert a[j]==expected[j]
   block=[(sha(ch),cb)]
   if j in samples:queries.append([j,cb,cb,cb])
  info.append((sha(ch),cb,block,int(off)))
  total['chunkBytes']+=cb
 total['chunks']=len(info);total['frameBytes']=len(f);total['headerBytes']=h;total['offsetIndexBytes']=ci;total['trailerAndMetaBytes']=len(f)-end-ci;total['dataRegionBytes']=n;total['orphanOrGapBytes']=n-total['chunkBytes'];total['allocatedBytes']=path.stat().st_blocks*512
 total['frameSHA']=sha(f);total['logicalSHA']=logical(expected);total['headerHex']=f[:90].hex();total['chunkHeaderHex']=s.get_chunk(0)[:32].hex()
 total['queries']=len(queries);total['fullChunkQueryBytes']=sum(q[1] for q in queries);total['selectedBlockWithHeaderBytes']=sum(q[2] for q in queries);total['selectedBlockPayloadBytes']=sum(q[3] for q in queries)
 return dict(total),info
result=[]
for per in (0,8,32,128):
 name='object' if not per else 'batch'+str(per);path=data/(name+'.b2');latest=data/(name+'-changed.b2')
 for q in (path,latest):
  if q.exists():q.unlink()
 kw=dict(urlpath=str(path),mode='w',cparams=cparams)
 arr=blosc2.BatchArray(items_per_block=per,**kw) if per else blosc2.ObjectArray(**kw)
 t=time.monotonic()
 if per:
  for i in range(0,len(rows),128):arr.append(rows[i:i+128])
 else:
  for r in rows:arr.append(r)
 write=time.monotonic()-t;del arr
 original,orig=inspect(path,per,rows);shutil.copyfile(path,latest);arr=blosc2.open(str(latest),mode='a')
 t=time.monotonic()
 if per:
  for j in sorted({i//128 for i in edits}):arr[j]=changed[128*j:128*(j+1)]
 else:
  for j in sorted(edits):arr[j]=changed[j]
 change=time.monotonic()-t;del arr
 after,new=inspect(latest,per,changed)
 oldblocks={b[0] for c in orig for b in c[2]};oldchunks={c[0] for c in orig}
 comparison=dict(changedChunks=sum(a[0]!=b[0] for a,b in zip(orig,new)),movedOffsets=sum(a[3]!=b[3] for a,b in zip(orig,new)),newChunkBytes=sum(c[1] for c in new if c[0] not in oldchunks),newBlockBytes=sum(b[1] for c in new for b in c[2] if b[0] not in oldblocks),newBlocks=sum(b[0] not in oldblocks for c in new for b in c[2]),writeSeconds=write,editSeconds=change)
 rec=dict(name=name,original=original,updated=after,comparison=comparison);result.append(rec);print(name,json.dumps(rec),flush=True)
 (p/'results.json').write_text(json.dumps(dict(source=str(source),sourceSHA=sha(source.read_bytes()),blosc2=blosc2.__version__,zstandard=zstandard.__version__,sample=samples,editSourceRows=[27,9999,19999],results=result),indent=2)+'\n')
