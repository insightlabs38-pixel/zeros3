from pathlib import Path
import hashlib,json,pyarrow as pa,pyarrow.parquet as pq,sys
out=Path(sys.argv[1]);out.mkdir(exist_ok=True)
src=Path('/tmp/zs-parquet5035/paths.json');raw=src.read_bytes();paths=json.loads(raw)
# Actual paths and real line coordinates. At least one row/path, up to three.
values=[(p,i) for p,n in sorted(paths.items()) for i in range(min(n,3))]
assert len(values)>4096 and len(set(p for p,i in values))>len(values)//4
for label,nullable,dictionary,encoding in [('wide-dict',False,True,None),('optional',True,True,None),('delta',False,False,'DELTA_BYTE_ARRAY')]:
 schema=pa.schema([pa.field('file_path',pa.string(),nullable=nullable,metadata={b'PARQUET:field_id':b'2147483546'}),pa.field('pos',pa.int64(),nullable=False,metadata={b'PARQUET:field_id':b'2147483545'})])
 q=out/(label+'.parquet')
 args=dict(use_dictionary=dictionary,compression='zstd',row_group_size=65536,write_page_checksum=True)
 if encoding:args['column_encoding']={'file_path':encoding}
 pq.write_table(pa.Table.from_arrays([pa.array([p for p,i in values]),pa.array([i for p,i in values],pa.int64())],schema=schema),q,**args)
 check=pq.read_table(q);assert list(zip(check['file_path'].to_pylist(),check['pos'].to_pylist()))==values
 h=hashlib.sha256()
 for p,i in values:
  b=p.encode();h.update(len(b).to_bytes(4,'little')+b+i.to_bytes(8,'little'))
 print(json.dumps(dict(profile=label,file=q.name,rows=len(values),unique=len(set(p for p,i in values)),sha=hashlib.sha256(q.read_bytes()).hexdigest(),logical_sha=h.hexdigest(),source_sha=hashlib.sha256(raw).hexdigest(),producer=pa.__version__),sort_keys=True))
