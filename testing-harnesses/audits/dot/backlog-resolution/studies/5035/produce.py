import hashlib,json,pathlib,sys,tarfile
import numpy as np
import pyarrow as pa,pyarrow.parquet as pq
r=pathlib.Path(__file__).resolve().parents[2]
source=r/'fixtures/tar5030/botocore-1.34.100.tar.gz'
pin=next(json.loads(l) for l in (r/'studies/5030/out/sources.jsonl').read_text().splitlines() if json.loads(l)['file']==source.name)
assert hashlib.sha256(source.read_bytes()).hexdigest()==pin['sha256']
rows={}
with tarfile.open(source,'r:gz') as t:
 for m in t:
  if m.isfile() and m.size<=4<<20:
   n=t.extractfile(m).read().count(b'\n')
   if n:
    key='s3://zeros3-research-source-archive/records/'+m.name
    assert key not in rows
    rows[key]=n
rows=dict(sorted(rows.items()))
out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True)
(out/'paths.json').write_text(json.dumps(rows,sort_keys=True,separators=(',',':'))+'\n')
schema=pa.schema([pa.field('file_path',pa.string(),nullable=False,metadata={b'PARQUET:field_id':b'2147483546'}),pa.field('pos',pa.int64(),nullable=False,metadata={b'PARQUET:field_id':b'2147483545'})])
h=hashlib.sha256()
for key,n in rows.items():
 b=key.encode();h.update(len(b).to_bytes(4,'little')+b+n.to_bytes(8,'little'))
print(json.dumps(dict(kind='source',file=source.name,sha=pin['sha256'],paths=len(rows),rows=sum(rows.values()),path_run_sha=h.hexdigest(),manifest_sha=hashlib.sha256((out/'paths.json').read_bytes()).hexdigest()),sort_keys=True),flush=True)
for typ,codec,dictionary in [('plain','NONE',False),('zstd','ZSTD',True)]:
 p=out/(typ+'.parquet');w=pq.ParquetWriter(p,schema,compression=codec,use_dictionary=['file_path'] if dictionary else False,data_page_version='1.0',data_page_size=1<<20,write_page_checksum=True)
 names=[];nums=[];limit=65536
 for key,n in rows.items():
  start=0
  while start<n:
   k=min(limit-len(names),n-start);names.extend([key]*k);nums.extend(range(start,start+k));start+=k
   if len(names)==limit:w.write_table(pa.Table.from_arrays([pa.array(names,pa.string()),pa.array(nums,pa.int64())],schema=schema));names=[];nums=[]
 if names:w.write_table(pa.Table.from_arrays([pa.array(names,pa.string()),pa.array(nums,pa.int64())],schema=schema))
 w.close();h=hashlib.sha256()
 with p.open('rb') as f:
  while b:=f.read(1<<20):h.update(b)
 m=pq.ParquetFile(p).metadata
 print(json.dumps(dict(kind='parquet',profile=typ,file=p.name,sha=h.hexdigest(),rows=m.num_rows,groups=m.num_row_groups,bytes=p.stat().st_size,producer=pa.__version__),sort_keys=True),flush=True)
