import pathlib,sys,hashlib,json,re
import pyarrow as pa, pyarrow.parquet as pq
out=pathlib.Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
s=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes()
assert hashlib.sha256(s).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
lines=s.decode().splitlines()
rows=[]
for name,n,group,version,codec,dictionary in [('lz4-small',128,128,'1.0','lz4',False),('lz4-v1',8192,1024,'1.0','lz4',True),('lz4-v2',8192,512,'2.0','lz4',False),('lz4-large',32768,4096,'2.0','lz4',True),('brotli-v1',2048,512,'1.0','brotli',False)]:
 vals=[lines[(i*31+17)%len(lines)] for i in range(n)]
 table=pa.table({'line':pa.array(vals), 'length':pa.array([len(x) if i%23 else None for i,x in enumerate(vals)],type=pa.int32()),'identifier':pa.array([(re.findall(r'\w+',x) or [''])[0] for x in vals])})
 path=out/(name+'.parquet')
 opts=dict(row_group_size=group,compression=codec,use_dictionary=dictionary,data_page_version=version,write_statistics=True,version='2.6')
 if codec=='brotli':opts['compression_level']=5
 pq.write_table(table,path,**opts)
 f=pq.ParquetFile(path);assert f.read().equals(table)
 codecs=sorted({f.metadata.row_group(i).column(j).compression for i in range(f.metadata.num_row_groups) for j in range(f.metadata.num_columns)})
 assert codecs==(['LZ4'] if codec=='lz4' else ['BROTLI']),codecs
 rows.append(dict(name=name,file=path.name,bytes=path.stat().st_size,sha=hashlib.file_digest(path.open('rb'),'sha256').hexdigest(),rows=n,groups=f.metadata.num_row_groups,codecs=codecs,producer=pa.__version__,version=version))
print(json.dumps(rows,sort_keys=True,indent=2))
