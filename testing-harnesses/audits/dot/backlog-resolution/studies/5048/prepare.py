import hashlib,json,pathlib,sys
import pyarrow as pa,pyarrow.parquet as pq
from pathlib import Path
root=Path(sys.argv[1]);root.mkdir(exist_ok=True)
p=Path('/tmp/zs-parquet5035/paths.json');paths=json.loads(p.read_text())
schema=pa.schema([pa.field('file_path',pa.string(),nullable=False,metadata={b'PARQUET:field_id':b'2147483546'}),pa.field('pos',pa.int64(),nullable=False,metadata={b'PARQUET:field_id':b'2147483545'})])
for label,count in [('small',128),('large',150000)]:
 names=[];pos=[]
 for k,n in paths.items():
  take=min(n,count-len(names))
  names.extend([k]*take);pos.extend(range(take))
  if len(names)==count:break
 assert len(names)==count
 q=root/(label+'.parquet');t=pa.Table.from_arrays([pa.array(names,pa.string()),pa.array(pos,pa.int64())],schema=schema)
 pq.write_table(t,q,use_dictionary=False,compression='snappy',data_page_size=1<<20,row_group_size=65536,data_page_version='1.0',write_page_checksum=True)
 h=hashlib.sha256()
 for k,v in zip(names,pos):
  b=k.encode();h.update(len(b).to_bytes(4,'little')+b+int(v).to_bytes(8,'little'))
 print(json.dumps(dict(file=q.name,profile=label,rows=count,sha=hashlib.sha256(q.read_bytes()).hexdigest(),source_paths_sha=hashlib.sha256(p.read_bytes()).hexdigest(),logical_sha=h.hexdigest(),bytes=q.stat().st_size,producer=pa.__version__),sort_keys=True))
