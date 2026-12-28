import pathlib,sys,json,hashlib,struct,pyarrow as pa
src=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True);m=json.load(open('studies/3210/out/result.json'))['sources'][0];b=(src/m['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==m['sha'];reader=pa.ipc.open_stream(b);schema=reader.schema;batches=list(reader);expected=[r for a in batches for r in a.to_pylist()]
def field(b,t,i):
 vt=t-struct.unpack_from('<i',b,t)[0];sz=struct.unpack_from('<H',b,vt)[0];slot=vt+4+2*i
 if slot+2>vt+sz:return None
 off=struct.unpack_from('<H',b,slot)[0];return t+off if off else None
def ptr(b,a):return a+struct.unpack_from('<I',b,a)[0]
def source_info(name,codec,legacy,version):
 buf=pa.BufferOutputStream()
 with pa.ipc.new_stream(buf,schema,options=pa.ipc.IpcWriteOptions(compression=codec,use_legacy_format=legacy,metadata_version=version,emit_dictionary_deltas=True)) as w:
  for a in batches:w.write_batch(a)
 raw=buf.getvalue().to_pybytes();assert pa.ipc.open_stream(raw).read_all().to_pylist()==expected;rd=pa.BufferReader(raw);m=pa.ipc.read_message(rd);end=rd.tell();meta=m.metadata.to_pybytes();z=struct.unpack_from('<I',meta)[0];version_at=field(meta,z,0);ver=struct.unpack_from('<h',meta,version_at)[0] if version_at is not None else 0;sc=ptr(meta,field(meta,z,2));f=field(meta,sc,3)
 features=[]
 if f is not None:
  a=ptr(meta,f);n=struct.unpack_from('<I',meta,a)[0];features=list(struct.unpack_from('<'+'q'*n,meta,a+4))
 eos=4 if legacy else 8;assert raw[-eos:]==(b'\0'*4 if legacy else b'\xff'*4+b'\0'*4)
 (root/name).write_bytes(raw)
 return dict(name=name,codec=codec,legacy=legacy,metadata_version=ver,features=features,schema_end=end,schema_sha=hashlib.sha256(raw[:end]).hexdigest(),bytes=len(raw),sha=hashlib.sha256(raw).hexdigest(),eos=eos),raw
cases=[]
for name,codec,legacy,ver in [('modern-zstd.arrows','zstd',False,pa.ipc.MetadataVersion.V5),('legacy-zstd.arrows','zstd',True,pa.ipc.MetadataVersion.V5),('modern-plain.arrows',None,False,pa.ipc.MetadataVersion.V5),('legacy-plain.arrows',None,True,pa.ipc.MetadataVersion.V5),('modern-v4.arrows',None,False,pa.ipc.MetadataVersion.V4)]:
 try:cases.append(source_info(name,codec,legacy,ver))
 except Exception as e:print('producer fail',name,str(e),file=sys.stderr)
mix=[]
for i,(a,aa) in enumerate(cases):
 for j,(b,bb) in enumerate(cases):
  raw=aa[:a['schema_end']]+aa[a['schema_end']:-a['eos']]+bb[b['schema_end']:-b['eos']]+b'\xff'*4+b'\0'*4
  try:rows=pa.ipc.open_stream(raw).read_all().to_pylist();ok=rows==expected+expected;reason=None
  except Exception as e:ok=False;reason=str(e)
  mix.append(dict(first=a['name'],second=b['name'],exact=ok,error=reason,bytes=len(raw),sha=hashlib.sha256(raw).hexdigest()))
print(json.dumps(dict(sources=[x[0]for x in cases],pairs=mix),indent=2))
