import hashlib,json,pathlib,re,sys
import pyarrow as pa,pyarrow.parquet as pq
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert hashlib.sha256(source).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';lines=source.decode().splitlines();dest=pathlib.Path(sys.argv[1]);dest.mkdir(exist_ok=True);selected=[lines[i*29]for i in range(8192)];table=pa.table({'line':selected,'length':[len(x)for x in selected],'head':[re.findall(r'\w+',x)[0]if re.findall(r'\w+',x)else None for x in selected]});out=[]
for page in ('1.0','2.0'):
 for level in (1,6,9):
  p=dest/f'gzip-v{page[0]}-level{level}.parquet';pq.write_table(table,p,compression='gzip',compression_level=level,data_page_version=page,use_dictionary=(level!=1),row_group_size=2048,data_page_size=32768,write_batch_size=128,write_page_checksum=True,write_page_index=True);f=pq.ParquetFile(p);assert f.read().equals(table);out.append(dict(name=p.name,path=str(p),physical=p.stat().st_size,footer=f.metadata.serialized_size,sha=hashlib.file_digest(p.open('rb'),'sha256').hexdigest(),producer=pa.__version__,level=level,page=page,rowgroups=f.metadata.num_row_groups))
print(json.dumps(out,indent=2))
