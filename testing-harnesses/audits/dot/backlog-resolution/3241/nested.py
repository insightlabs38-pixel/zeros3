import pathlib,sys,json,hashlib,struct,pyarrow as pa
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);eos=b'\xff'*4+b'\0'*4
def field(b,t,i):
 vt=t-struct.unpack_from('<i',b,t)[0];size=struct.unpack_from('<H',b,vt)[0];slot=vt+4+2*i
 if slot+2>vt+size:return None
 off=struct.unpack_from('<H',b,slot)[0];return t+off if off else None
def ptr(b,a):return a+struct.unpack_from('<I',b,a)[0]
def batch(k):
 vals=[['a','b'],['a','b','c'],['x','y','z'],['x','y','z','w']][k]
 inner=pa.DictionaryArray.from_arrays(pa.array([0,1,len(vals)-1,0,1,0],type=pa.int8()),pa.array(vals))
 lists=pa.ListArray.from_arrays(pa.array([0,2,4,6],type=pa.int32()),inner)
 outer=pa.DictionaryArray.from_arrays(pa.array([0,2,1,0],type=pa.int16()),lists)
 topvals=['north','south']+['t'+str(i) for i in range(k)]
 top=pa.DictionaryArray.from_arrays(pa.array([0,1,len(topvals)-1,0],type=pa.int16()),pa.array(topvals))
 return pa.record_batch([outer,top],names=['dictionary_of_nested_dictionary','top'])
batches=[batch(k)for k in range(4)];schema=batches[0].schema;expected=[x for b in batches for x in b.to_pylist()]
buf=pa.BufferOutputStream()
with pa.ipc.new_stream(buf,schema,options=pa.ipc.IpcWriteOptions(emit_dictionary_deltas=True,compression='zstd')) as w:
 for b in batches:w.write_batch(b)
raw=buf.getvalue().to_pybytes();assert pa.ipc.open_stream(raw).read_all().to_pylist()==expected;(root/'nested.arrows').write_bytes(raw)
r=pa.BufferReader(raw);messages=[];se=0
while r.tell()<len(raw):
 start=r.tell()
 try:m=pa.ipc.read_message(r)
 except EOFError:assert start+8==len(raw);break
 end=r.tell();z=dict(start=start,end=end,type=str(m.type))
 if z['type']=='schema':se=end
 if z['type']=='dictionary':
  d=m.metadata.to_pybytes();a=struct.unpack_from('<I',d)[0];t=ptr(d,field(d,a,2));i=field(d,t,0);delta=field(d,t,2);z.update(id=struct.unpack_from('<q',d,i)[0]if i is not None else 0,delta=bool(d[delta])if delta is not None else False)
 messages.append(z)
rec=[i for i,m in enumerate(messages)if m['type']=='record batch'];cases=[]
for want in [[0],[1],[2],[3],[0,3],[1,3]]:
 first,last=rec[want[0]],rec[want[-1]];full=[];minlater=[];chains={};ordinal=0
 for j,m in enumerate(messages):
  if m['type']=='schema':continue
  if j>last:break
  if m['type']=='dictionary':
   full.append(j)
   if j<first:
    if m['delta']:chains[m['id']].append(j)
    else:chains[m['id']]=[j]
   else:minlater.append(j)
  else:
   if ordinal in want:full.append(j);minlater.append(j)
   ordinal+=1
 minimal=sorted([j for q in chains.values() for j in q]+minlater)
 exp=[r for i in want for r in batches[i].to_pylist()]
 def check(ids):
  b=raw[:se]+b''.join(raw[messages[j]['start']:messages[j]['end']] for j in ids)+eos
  try:got=pa.ipc.open_stream(b).read_all().to_pylist();return dict(bytes=len(b),exact=got==exp,error=None)
  except Exception as e:return dict(bytes=len(b),exact=False,error=str(e))
 q=check(full);z=check(minimal);assert q['exact'];cases.append(dict(selection=want,conservative=q,naive_minimal=z))
print(json.dumps(dict(source_sha=hashlib.sha256(raw).hexdigest(),schema=str(schema),messages=messages,cases=cases),indent=2))
