from pathlib import Path
import hashlib,json,sys
import pyarrow as pa,pyarrow.parquet as pq
s=Path('/tmp/zs-base235/zeros3.go').read_bytes();assert hashlib.sha256(s).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';body=s[:4200000];out=Path(sys.argv[1]);out.mkdir(exist_ok=True);rows=[]
for codec,n in [('none',619),('snappy',1800),('mixed',0)]:
 if n: chunks=[body[i:i+n]for i in range(0,len(body),n)]
 else:
  chunks=[];pos=0
  while pos<len(body):
   step=(73,1100,151)[(len(chunks)//67)%3];chunks.append(body[pos:pos+step]);pos+=step
 t=pa.table({'originalBytes':pa.array(chunks,type=pa.binary())});p=out/(codec+'.parquet');pq.write_table(t,p,use_dictionary=False,compression='snappy'if codec=='mixed'else codec,data_page_version='1.0',write_statistics=True,write_page_index=False,data_page_size=32768 if codec=='mixed'else 65536,write_batch_size=32,row_group_size=1024);f=pq.ParquetFile(p);assert f.read().equals(t);rows.append(dict(name=p.name,path=str(p),sha=hashlib.file_digest(p.open('rb'),'sha256').hexdigest(),physical=p.stat().st_size,footer=f.metadata.serialized_size,rowgroups=f.metadata.num_row_groups,cols=1,producer=pa.__version__))
print(json.dumps(rows,indent=2))
