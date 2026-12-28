import pathlib,sys,csv,json,hashlib,struct,pyarrow as pa
src=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True);assert hashlib.sha256(src.read_bytes()).hexdigest()=='caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3';r=list(csv.DictReader(src.open()))
s=pathlib.Path('studies/3210/producer.py').read_text();exec(s[s.index('schema=pa.schema'):s.index('def produce(')])
def blocks(footer,root,idx):
 p=field(footer,root,idx)
 if p is None:return []
 q=indirect(footer,p);n=struct.unpack_from('<I',footer,q)[0];q+=4;assert q+24*n<=len(footer)
 return [tuple(struct.unpack_from('<qi4xq',footer,q+i*24)) for i in range(n)]
def actual(name,codec,start):
 rows=(r[start:]+r[:start])*20;d=[[],[]];expected=[];buf=pa.BufferOutputStream()
 with pa.ipc.new_file(buf,schema,options=pa.ipc.IpcWriteOptions(compression=codec,emit_dictionary_deltas=True)) as writer:
  for k in range(0,len(rows),512):
   part=rows[k:k+512];arrays=[]
   for j,col in enumerate(['state','city']):
    for x in part:
     if x[col] not in d[j]:d[j].append(x[col])
    arrays.append(pa.DictionaryArray.from_arrays(pa.array([d[j].index(x[col]) for x in part],type=pa.int16()),pa.array(d[j],type=pa.string())))
   for col in ['latitude','longitude']:arrays.append(pa.array([float(x[col]) for x in part],type=pa.float64()))
   b=pa.record_batch(arrays,schema=schema);writer.write_batch(b);expected+=b.to_pylist()
 raw=buf.getvalue().to_pybytes();assert raw[:6]==b'ARROW1' and raw[-6:]==b'ARROW1';assert pa.ipc.open_file(raw).read_all().to_pylist()==expected
 size=struct.unpack_from('<I',raw,len(raw)-10)[0];footer_at=len(raw)-10-size;footer=raw[footer_at:footer_at+size];ft=struct.unpack_from('<I',footer)[0];dd=blocks(footer,ft,2);rr=blocks(footer,ft,3)
 rd=pa.BufferReader(raw);rd.seek(8);m=pa.ipc.read_message(rd);assert str(m.type)=='schema';schema_end=rd.tell();schema_wire=raw[8:schema_end]
 chunks=[];meta=[];deltas=0
 for kind,bb in [('dictionary',dd),('record batch',rr)]:
  for off,meta_len,body_len in bb:
   assert off>=schema_end and meta_len>=8 and off+meta_len+body_len<=footer_at
   rb=pa.BufferReader(raw);rb.seek(off);m=pa.ipc.read_message(rb);assert str(m.type)==kind and rb.tell()==off+meta_len+body_len
   q=dict(type=kind,offset=off,meta_bytes=meta_len,body_bytes=body_len)
   if kind=='dictionary':
    a=m.metadata.to_pybytes();t=struct.unpack_from('<I',a)[0];z=indirect(a,field(a,t,2));idat=field(a,z,0);delta=field(a,z,2);q.update(id=struct.unpack_from('<q',a,idat)[0]if idat is not None else 0,delta=bool(a[delta]) if delta is not None else False);deltas+=int(q['delta'])
   meta.append(q);chunks.append(raw[off:off+meta_len+body_len])
 stream=schema_wire+b''.join(chunks)+eos;got=pa.ipc.open_stream(stream).read_all().to_pylist();assert got==expected
 (root/name).write_bytes(raw);(root/(name+'.arrows')).write_bytes(stream)
 return dict(file=name,sha=hashlib.sha256(raw).hexdigest(),bytes=len(raw),schema_start=8,schema_end=schema_end,schema_sha=hashlib.sha256(schema_wire).hexdigest(),footer_start=footer_at,footer_bytes=size,blocks=meta,deltas=deltas,rows=len(expected),stream_bytes=len(stream),stream_sha=hashlib.sha256(stream).hexdigest())
out=[actual('large-zstd.arrow','zstd',0),actual('large-lz4.arrow','lz4',137)]
print(json.dumps(out,indent=2))
