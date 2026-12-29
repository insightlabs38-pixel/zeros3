import hashlib,json,pathlib,re,sys
import pyarrow as pa
import pyarrow.parquet as pq
src=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert hashlib.sha256(src).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';lines=src.decode().splitlines();dest=pathlib.Path(sys.argv[1]);dest.mkdir(exist_ok=True)
sel=[lines[i*37]for i in range(4096)];table=pa.table({'line':sel,'len':[len(x)for x in sel],'token':[re.findall(r'\w+',x)[0]if re.findall(r'\w+',x)else None for x in sel]});out=[]
for codec,idx,dict_,rg in [('snappy',True,True,512),('gzip',False,False,1024),('zstd',True,False,256)]:
 p=dest/(codec+'.parquet');pq.write_table(table,p,compression=codec,write_page_index=idx,use_dictionary=dict_,row_group_size=rg,data_page_version='2.0');pf=pq.ParquetFile(p);assert table.equals(pf.read());out.append(dict(name=p.name,path=str(p),cols=3,rows=4096,rowgroups=pf.metadata.num_row_groups,footer=pf.metadata.serialized_size,physical=p.stat().st_size,sha=hashlib.file_digest(p.open('rb'),'sha256').hexdigest(),producer=pa.__version__))
print(json.dumps(out,indent=2))
