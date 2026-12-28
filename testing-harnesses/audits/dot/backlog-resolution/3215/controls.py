import pathlib,sys,json,hashlib,pyarrow as pa
src=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);m=json.load(open('studies/3210/out/result.json'))['sources'][0];b=(src/m['file']).read_bytes();assert hashlib.sha256(b).hexdigest()==m['sha']
table=pa.ipc.open_stream(b).read_all();changed=table.rename_columns(['different_state']+table.column_names[1:]);buf=pa.BufferOutputStream()
with pa.ipc.new_stream(buf,changed.schema,options=pa.ipc.IpcWriteOptions(compression='zstd',emit_dictionary_deltas=True)) as w:w.write_table(changed)
other=buf.getvalue().to_pybytes();assert pa.ipc.open_stream(other).read_all().to_pylist()==changed.to_pylist()
# Structurally complete messages except source-initial dictionaries removed;
# a stream composer must not let prior source dictionary state fill the gap.
msg=m['messages'];schema=b[:m['schema_end']];first_record=next(x for x in msg if x['type']=='record batch');missing=schema+b[first_record['start']:]
trunc=b[:-9]
files={'different-schema.arrows':other,'missing-initial-dictionary.arrows':missing,'incomplete-frame.arrows':trunc}
for name,x in files.items():(out/name).write_bytes(x)
print(json.dumps({name:dict(bytes=len(x),sha=hashlib.sha256(x).hexdigest()) for name,x in files.items()},indent=2))
