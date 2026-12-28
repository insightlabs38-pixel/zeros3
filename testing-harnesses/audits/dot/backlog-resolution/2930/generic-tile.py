import pathlib,sys,struct,hashlib,json,zlib,shutil,tiledb,numpy as np
src=pathlib.Path(sys.argv[1]);p=pathlib.Path(sys.argv[2])
reuse="--reuse" in sys.argv[3:]
if not reuse:shutil.copytree(src,p)
ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
for ts in (() if reuse else (4000,5000)):
 with tiledb.open(str(p),'w',timestamp=ts,ctx=ctx) as a:
  a.meta['station']='weather' if ts==4000 else 'weather-revised'
  a.meta['rows']=np.int32(835 if ts==4000 else 836)
  if ts==4000:a.meta['large']=np.arange(200000,dtype=np.int32)
  if ts==5000:del a.meta['large']
def sha(b):return hashlib.sha256(b).hexdigest()
def tile(b):
 v,persist,logical,dt,cell,enc,ps=struct.unpack_from('<IQQB QB I',b);assert v==22 and enc==0 and 34+ps+persist==len(b)
 pipeline=b[34:34+ps];cap,n=struct.unpack_from('<II',pipeline);assert n==1 and pipeline[8]==1 and len(pipeline)==18
 count=struct.unpack_from('<Q',b,34+ps)[0];pos=42+ps;decoded=[];chunks=[]
 for i in range(count):
  orig,filtered,meta=struct.unpack_from('<III',b,pos);pos+=12;m=b[pos:pos+meta];pos+=meta;d=b[pos:pos+filtered];pos+=filtered
  nm,nd=struct.unpack_from('<II',m);assert nm==0 and len(m)==8+8*nd
  off=0;parts=[]
  for j in range(nd):
   a,c=struct.unpack_from('<II',m,8+8*j)
   part=zlib.decompress(d[off:off+c]);off+=c;assert len(part)==a;parts.append(part)
  assert off==len(d) and sum(map(len,parts))==orig
  decoded.extend(parts);chunks.append([orig,filtered,meta,nd])
 assert pos==len(b) and sum(map(len,decoded))==logical
 return b''.join(decoded),dict(version=v,wire=len(b),logical=logical,cell=cell,datatype=dt,chunk_count=count,chunks=chunks)
rows=[]
for f in sorted(list((p/'__schema').glob('*'))+list((p/'__meta').glob('*'))):
 if not f.is_file():continue
 data,info=tile(f.read_bytes());info.update(path=str(f.relative_to(p)),sha=sha(data),wire_sha=sha(f.read_bytes()),prefix=data[:80].hex())
 if f.parent.name=='__meta':
  # Actual keys/values against separately reopened typed producer metadata.
  info['station_value_present']=b'weather' in data
  info['sequence_present']=np.arange(200000,dtype='<i4').tobytes() in data
 rows.append(info)
checks=[]
for ts in (4000,5000):
 with tiledb.open(str(p),'r',timestamp=ts,ctx=ctx) as a:
  d=dict(a.meta);large=d.pop('large',None)
  assert d['station']==('weather' if ts==4000 else 'weather-revised') and d['rows']==(835 if ts==4000 else 836)
  if ts==4000:assert np.array_equal(np.array(large),np.arange(200000))
  else:assert large is None
  checks.append(dict(ts=ts,meta={k:(int(v) if isinstance(v,np.integer) else v) for k,v in d.items()},large=None if large is None else sha(np.array(large,dtype='<i4').tobytes())))
print(json.dumps(dict(tiles=rows,logical_checks=checks),indent=2))
