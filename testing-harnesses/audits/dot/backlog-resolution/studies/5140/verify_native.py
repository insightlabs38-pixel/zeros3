import pathlib,json,gzip,sys,hashlib
import pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);source=pathlib.Path(sys.argv[2]);lines=[]
with gzip.open(source,'rb') as f:
 for i in range(128):lines.append(f.readline().rstrip(b'\n').decode())
roots=set()
for name,start,codec in [('first',0,'SNAPPY'),('second',17,'SNAPPY'),('cli',0,'SNAPPY'),('none',0,'UNCOMPRESSED'),('zstd',0,'ZSTD')]:
 p=root/(name+'.parquet');r=pq.ParquetFile(p);schema=r.schema_arrow;meta=schema.metadata;assert len(meta[b'zeros3.commitment'])==64;roots.add(meta[b'zeros3.commitment'])
 fields=json.loads(meta[b'zeros3.fields']);by={x['name']:x for x in fields};assert len(fields)==3 and {x['id'] for x in fields}=={1,2,3}
 for field in fields:assert schema.field(field['name']).metadata[b'PARQUET:field_id']==str(field['id']).encode()
 rows=[]
 for i in range(r.num_row_groups):
  b=r.read_row_group(i);b.validate(full=True);rows+=b.to_pylist()
  for j in range(r.metadata.row_group(i).num_columns):assert r.metadata.row_group(i).column(j).compression==codec
 assert len(rows)==17
 for i,x in enumerate(rows,start):
  assert x['id']==i and x['payload']==lines[i]
  assert x[by['note']['state']]==i%3
  assert x['note']==('note' if i%3==2 else None)
 print(json.dumps(dict(name=name,start=start,rows=17,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),root=meta[b'zeros3.commitment'].decode(),exact=True,pyarrow=pa.__version__)))
assert len(roots)==1 and (root/'first.parquet').read_bytes()==(root/'cli.parquet').read_bytes()
