import pathlib,sys,hashlib,json,re
import pyarrow as pa
import pyarrow.parquet as pq
base=pathlib.Path(sys.argv[1]);out=base/'zs-pq-wide-mixed3731';out.mkdir(exist_ok=True)
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert hashlib.sha256(source).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
lines=source.decode().splitlines();tokens=[re.findall(r'[\w]+|[^\w\s]',x)for x in lines]
rows=2048
result=[]
for cols,rg,mode in [(128,16,'mixed'),(128,16,'dict'),(256,16,'mixed'),(256,16,'dict'),(256,8,'mixed')]:
 arrays=[]
 for col in range(cols):
  shift,slot=divmod(col,8)
  vals=[]
  for row in range(rows):
   ts=tokens[(row*11+shift*19)%len(tokens)]
   vals.append(ts[slot] if slot<len(ts) else None)
  arrays.append(pa.array(vals,type=pa.string()))
 table=pa.table(arrays,names=[f'token{c:03d}'for c in range(cols)])
 path=out/f'cols{cols}-rg{rg}-{mode}.parquet'
 pq.write_table(table,path,row_group_size=rg,use_dictionary=True if mode=='dict' else [f'token{c:03d}' for c in range(0,cols,2)],compression='snappy',write_statistics=True,data_page_version='2.0',version='2.6')
 pf=pq.ParquetFile(path);got=pf.read();assert table.equals(got)
 result.append(dict(name=path.name,path=str(path),cols=cols,rows=rows,rowgroups=pf.metadata.num_row_groups,footer=pf.metadata.serialized_size,physical=path.stat().st_size,sha=hashlib.file_digest(path.open('rb'),'sha256').hexdigest(),codec_layout=mode,producer=pa.__version__,source_sha=hashlib.sha256(source).hexdigest()))
 print('.',file=sys.stderr,flush=True)
print(json.dumps(result,indent=2))
