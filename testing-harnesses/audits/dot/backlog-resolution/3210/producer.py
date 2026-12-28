import pathlib,sys,csv,hashlib,json,struct,pyarrow as pa
src=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True);assert hashlib.sha256(src.read_bytes()).hexdigest()=='caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3'
r=list(csv.DictReader(src.open()));schema=pa.schema([('state',pa.dictionary(pa.int16(),pa.string())),('city',pa.dictionary(pa.int16(),pa.string())),('latitude',pa.float64()),('longitude',pa.float64())])
eos=b'\xff'*4+b'\0'*4
def field(b,t,i):
 vt=t-struct.unpack_from('<i',b,t)[0];size=struct.unpack_from('<H',b,vt)[0];slot=vt+4+2*i
 if slot+2>vt+size:return None
 n=struct.unpack_from('<H',b,slot)[0];return t+n if n else None
def indirect(b,at):return at+struct.unpack_from('<I',b,at)[0]
def info(b):
 rd=pa.BufferReader(b);messages=[];schema_end=0
 while rd.tell()<len(b):
  start=rd.tell()
  try:m=pa.ipc.read_message(rd)
  except EOFError:assert start+8==len(b) and b[start:]==eos;break
  end=rd.tell();typ=str(m.type);a=dict(start=start,end=end,type=typ)
  if typ=='schema':assert start==0;schema_end=end
  if typ=='dictionary':
   d=m.metadata.to_pybytes();t=struct.unpack_from('<I',d)[0];z=indirect(d,field(d,t,2));idat=field(d,z,0);delta=field(d,z,2);a.update(id=struct.unpack_from('<q',d,idat)[0] if idat is not None else 0,delta=bool(d[delta]) if delta is not None else False)
  messages.append(a)
 return schema_end,messages
def produce(name,codec,start):
 rows=r[start:start+600];dicts=[[],[]];expected=[];buf=pa.BufferOutputStream()
 with pa.ipc.new_stream(buf,schema,options=pa.ipc.IpcWriteOptions(compression=codec,emit_dictionary_deltas=True)) as writer:
  for k in range(4):
   part=rows[k*150:(k+1)*150];arrays=[]
   for j,col in enumerate(['state','city']):
    if k==2:dicts[j]=[] # force full replacement
    for x in part:
     if x[col] not in dicts[j]:dicts[j].append(x[col])
    a=pa.DictionaryArray.from_arrays(pa.array([dicts[j].index(x[col]) for x in part],type=pa.int16()),pa.array(dicts[j],type=pa.string()));arrays.append(a)
   for col in ['latitude','longitude']:arrays.append(pa.array([float(x[col]) for x in part],type=pa.float64()))
   batch=pa.record_batch(arrays,schema=schema);writer.write_batch(batch);expected+=batch.to_pylist()
 b=buf.getvalue().to_pybytes();assert pa.ipc.open_stream(b).read_all().to_pylist()==expected;se,msg=info(b);p=root/name;p.write_bytes(b)
 return dict(file=name,codec=codec,bytes=len(b),sha=hashlib.sha256(b).hexdigest(),schema_end=se,schema_sha=hashlib.sha256(b[:se]).hexdigest(),messages=msg,rows=len(expected),row_sha=hashlib.sha256(json.dumps(expected,sort_keys=True,separators=(',',':')).encode()).hexdigest()),expected
xs=[];allrows=[]
for name,codec,start in [('airport-zstd.arrows','zstd',0),('airport-lz4.arrows','lz4',700),('airport-zstd2.arrows','zstd',1400)]:
 x,values=produce(name,codec,start);xs.append(x);allrows+=values
first=(root/xs[0]['file']).read_bytes();se=xs[0]['schema_end'];chunks=[]
for x in xs:
 b=(root/x['file']).read_bytes();assert b[:x['schema_end']]==first[:se] and b.endswith(eos)
 state=set()
 for m in x['messages']:
  if m['type']=='dictionary':
   if m['delta']:assert m['id'] in state
   state.add(m['id'])
  elif m['type']=='record batch':assert state=={0,1}
 chunks.append(b[x['schema_end']:-8])
out=first[:se]+b''.join(chunks)+eos;assert pa.ipc.open_stream(out).read_all().to_pylist()==allrows
(root/'merged.arrows').write_bytes(out)
ds=sum(x['delta'] for s in xs for x in s['messages'] if x['type']=='dictionary')
print(json.dumps(dict(sources=xs,merged_bytes=len(out),merged_sha=hashlib.sha256(out).hexdigest(),merged_rows=len(allrows),merged_row_sha=hashlib.sha256(json.dumps(allrows,sort_keys=True,separators=(',',':')).encode()).hexdigest(),dictionary_deltas=ds,source_bytes=sum(x['bytes'] for x in xs),arrow=pa.__version__),indent=2))
