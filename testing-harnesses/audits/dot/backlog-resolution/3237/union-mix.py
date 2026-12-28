import pathlib,sys,json,hashlib,struct,pyarrow as pa
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
def batch(reverse):
 dense=pa.UnionArray.from_dense(pa.array([3,9,3,9],type=pa.int8()),pa.array([0,0,1,1],type=pa.int32()),[pa.array([5,7],type=pa.int32()),pa.array(['a','b'])],field_names=['i','s'],type_codes=[3,9])
 sparse=pa.UnionArray.from_sparse(pa.array([4,8,4,8],type=pa.int8()),[pa.array([1,None,3,None],type=pa.int32()),pa.array([None,'x',None,'y'])],field_names=['i','s'],type_codes=[4,8])
 nested=pa.array([[1,2],None,[],[3]],type=pa.list_(pa.int16()));dic=pa.DictionaryArray.from_arrays(pa.array([0,1,None,0],type=pa.int16()),pa.array(['north','south']))
 b=pa.record_batch([dense,sparse,nested,dic],names=['dense','sparse','list','dictionary'])
 return b.take(pa.array([3,2,1,0])) if reverse else b
batches=[batch(False),batch(True)];schema=batches[0].schema;expected=[x for b in batches for x in b.to_pylist()]
def produce(name,legacy,version):
 buf=pa.BufferOutputStream()
 with pa.ipc.new_stream(buf,schema,options=pa.ipc.IpcWriteOptions(use_legacy_format=legacy,metadata_version=version)) as w:
  for b in batches:w.write_batch(b)
 raw=buf.getvalue().to_pybytes();assert pa.ipc.open_stream(raw).read_all().to_pylist()==expected;rd=pa.BufferReader(raw);m=pa.ipc.read_message(rd);end=rd.tell();eos=4 if legacy else 8
 (root/name).write_bytes(raw);return dict(name=name,version=str(version),legacy=legacy,schema_end=end,eos=eos,sha=hashlib.sha256(raw).hexdigest(),bytes=len(raw)),raw
cases=[]
for version in [pa.ipc.MetadataVersion.V4,pa.ipc.MetadataVersion.V5]:
 for legacy in [False,True]:
  try:cases.append(produce(f'union-v{version}-legacy{legacy}.arrows',legacy,version))
  except Exception as e:print('actual producer refusal',version,legacy,str(e),file=sys.stderr)
mix=[]
for a,aa in cases:
 for b,bb in cases:
  z=aa[:a['schema_end']]+aa[a['schema_end']:-a['eos']]+bb[b['schema_end']:-b['eos']]+b'\xff'*4+b'\0'*4
  try:q=pa.ipc.open_stream(z).read_all();ok=q.to_pylist()==expected+expected and q.schema.equals(schema,check_metadata=True);error=None
  except Exception as e:ok=False;error=str(e)
  mix.append(dict(first=a['name'],second=b['name'],exact=ok,error=error,sha=hashlib.sha256(z).hexdigest(),bytes=len(z)))
print(json.dumps(dict(sources=[x[0]for x in cases],pairs=mix),indent=2))
