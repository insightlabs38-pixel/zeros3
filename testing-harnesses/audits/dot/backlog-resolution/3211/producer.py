import pathlib,sys,json,csv,hashlib,struct,pyarrow as pa
src=pathlib.Path(sys.argv[1]);root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True);assert hashlib.sha256(src.read_bytes()).hexdigest()=='caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3';r=list(csv.DictReader(src.open()))
s=pathlib.Path('studies/3210/producer.py').read_text();exec(s[s.index('schema=pa.schema'):s.index('def produce(')])
# All records originate from actual source; repeat complete data in a
# deliberately controlled multi-batch history to cross native chunk sizes.
xs=[];expected=[]
for name,codec,shift in [('large-zstd.arrows','zstd',0),('large-lz4.arrows','lz4',137)]:
 buf=pa.BufferOutputStream();rows=r[shift:]+r[:shift];d=[[],[]];exp=[]
 with pa.ipc.new_stream(buf,schema,options=pa.ipc.IpcWriteOptions(compression=codec,emit_dictionary_deltas=True)) as writer:
  for cycle in range(20):
   if cycle%5==0:d=[[],[]]
   for i in range(0,len(rows),512):
    part=rows[i:i+512];arrays=[]
    for j,col in enumerate(['state','city']):
     for x in part:
      if x[col] not in d[j]:d[j].append(x[col])
     arrays.append(pa.DictionaryArray.from_arrays(pa.array([d[j].index(x[col]) for x in part],type=pa.int16()),pa.array(d[j],type=pa.string())))
    for col in ['latitude','longitude']:arrays.append(pa.array([float(x[col]) for x in part],type=pa.float64()))
    batch=pa.record_batch(arrays,schema=schema);writer.write_batch(batch);exp.extend(batch.to_pylist())
 b=buf.getvalue().to_pybytes();assert pa.ipc.open_stream(b).read_all().to_pylist()==exp;se,msg=info(b);(root/name).write_bytes(b);xs.append(dict(file=name,sha=hashlib.sha256(b).hexdigest(),bytes=len(b),schema_end=se,schema_sha=hashlib.sha256(b[:se]).hexdigest(),messages=msg,rows=len(exp)));expected+=exp
a=(root/xs[0]['file']).read_bytes();schema_wire=a[:xs[0]['schema_end']];parts=[]
for x in xs:
 b=(root/x['file']).read_bytes();assert b[:x['schema_end']]==schema_wire and b[-8:]==eos;parts.append(b[x['schema_end']:-8])
out=schema_wire+b''.join(parts)+eos;assert pa.ipc.open_stream(out).read_all().to_pylist()==expected;(root/'merged.arrows').write_bytes(out)
# Same bytes but a source ending with complete last message and no EOS is
# allowed by Arrow streaming format. External reader must agree.
truncated_marker=a[:-8];assert pa.ipc.open_stream(truncated_marker).read_all().to_pylist()==pa.ipc.open_stream(a).read_all().to_pylist();(root/'large-no-eos.arrows').write_bytes(truncated_marker)
print(json.dumps(dict(sources=xs,merged_sha=hashlib.sha256(out).hexdigest(),merged_bytes=len(out),merged_rows=len(expected),no_eos=dict(file='large-no-eos.arrows',sha=hashlib.sha256(truncated_marker).hexdigest(),bytes=len(truncated_marker),rows=xs[0]['rows']),source_bytes=sum(x['bytes'] for x in xs),source_note='actual FAA-derived numerical/category rows deliberately repeated20 complete cycles, rotated second source, controlled full resets and dictionary deltas'),indent=2))
