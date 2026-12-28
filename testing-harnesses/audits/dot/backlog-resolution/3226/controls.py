import pathlib,sys,struct,hashlib,json,pyarrow as pa
src=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True);manifest=json.load(open('studies/3222/out/result.json'))['cases'];out=[]
for q in manifest:
 b=(src/q['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==q['sha'];stream=b[8:q['schema_end']]+b'\xff'*4+b'\0'*4;f=pa.ipc.open_file(b);s=pa.ipc.open_stream(stream);assert f.schema.equals(s.schema,check_metadata=True) and s.read_all().num_rows==0
 out.append(dict(file=q['file'],sha=q['sha'],stream_sha=hashlib.sha256(stream).hexdigest(),stream_bytes=len(stream),rows=0))
# Schema-only local mismatch control: exact initial rich schema but footer
# from valid scale-changed schema-only file, same framing and no records.
a=(src/'rich.arrow').read_bytes();b=(src/'scale.arrow').read_bytes();al=struct.unpack_from('<I',a,len(a)-10)[0];bl=struct.unpack_from('<I',b,len(b)-10)[0]
bad=a[:len(a)-10-al]+b[len(b)-10-bl:];rd=pa.BufferReader(bad);rd.seek(8);head=pa.ipc.read_schema(pa.ipc.read_message(rd));footer=pa.ipc.open_file(bad).schema;assert not head.equals(footer,check_metadata=True);(root/'schema-mismatch.arrow').write_bytes(bad)
# File-level custom metadata is not part of a stream schema.
p=root/'footer-meta.arrow'
with pa.OSFile(str(p),'wb') as f:
 with pa.ipc.new_file(f,head,metadata={b'file-only':b'evidence'}):pass
b=p.read_bytes();rr=pa.ipc.open_file(b);assert rr.metadata[b'file-only']==b'evidence'
print(json.dumps(dict(schemas=out,controls=[dict(file='schema-mismatch.arrow',sha=hashlib.sha256(bad).hexdigest(),bytes=len(bad)),dict(file='footer-meta.arrow',sha=hashlib.sha256(b).hexdigest(),bytes=len(b))]),indent=2))
