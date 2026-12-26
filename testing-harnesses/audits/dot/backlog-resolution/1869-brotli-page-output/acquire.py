from pathlib import Path
import pyarrow as pa,pyarrow.parquet as pq,hashlib,json,sys
root=Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
src=Path('/tmp/zs-base211/zeros3.go').read_bytes()
lines=src.decode('utf-8').splitlines()
t=pa.table({'line':lines,'line_length':[len(l.encode()) for l in lines],'ordinal':list(range(len(lines)))})
rows=[]
for page in (32768,262144,1048576):
 p=root/f'go-lines-{page}.parquet'
 pq.write_table(t,p,compression='brotli',compression_level=8,use_dictionary=False,data_page_size=page,write_batch_size=256,row_group_size=32768,data_page_version='1.0')
 f=pq.ParquetFile(p)
 assert f.read().equals(t)
 rows.append(dict(name=p.name,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size,rows=f.metadata.num_rows,rowgroups=f.metadata.num_row_groups,page_request=page))
print(json.dumps(dict(pyarrow=pa.__version__,source_sha256=hashlib.sha256(src).hexdigest(),rows=rows),indent=2))
