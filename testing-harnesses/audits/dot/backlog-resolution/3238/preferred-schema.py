import pathlib,sys,json,hashlib,struct,pyarrow as pa
base=pathlib.Path(sys.argv[1]);out=[]
for n,dirname in [('3236','zs-ipc-schema-mix3236'),('3237','zs-ipc-union3237')]:
 m=json.load(open('studies/'+n+'/out/result.json'));root=base/dirname;files=[]
 for x in m['sources']:
  b=(root/x['name']).read_bytes();assert hashlib.sha256(b).hexdigest()==x['sha'];rd=pa.BufferReader(b);msg=pa.ipc.read_message(rd);meta=msg.metadata.to_pybytes();z=struct.unpack_from('<I',meta)[0];vt=z-struct.unpack_from('<i',meta,z)[0];off=struct.unpack_from('<H',meta,vt+4)[0];ver=struct.unpack_from('<h',meta,z+off)[0]if off else 0;modern=struct.unpack_from('<I',b)[0]==0xffffffff
  files.append((x,b,ver,modern,pa.ipc.open_stream(b).read_all().to_pylist()))
 for i,a in enumerate(files):
  for j,b in enumerate(files):
   ai,aa,av,am,ar=a;bi,bb,bv,bm,br=b
   chosen=0 if (av,am)>=(bv,bm)else 1;q=aa[:ai['schema_end']] if chosen==0 else bb[:bi['schema_end']]
   ret=q+aa[ai['schema_end']:-ai['eos']]+bb[bi['schema_end']:-bi['eos']]+b'\xff'*4+b'\0'*4
   table=pa.ipc.open_stream(ret).read_all();assert table.to_pylist()==ar+br
   out.append(dict(group=n,first=ai['name'],second=bi['name'],schema_source=chosen,schema_sha=hashlib.sha256(q).hexdigest(),schema_version=max(av,bv),rows=len(ar)+len(br),bytes=len(ret),sha=hashlib.sha256(ret).hexdigest()))
print(json.dumps(out,indent=2))
