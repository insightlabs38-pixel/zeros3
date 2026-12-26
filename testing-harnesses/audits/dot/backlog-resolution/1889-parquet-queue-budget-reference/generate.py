import pathlib,sys,hashlib,json
import pyarrow as pa,pyarrow.parquet as pq
d=pathlib.Path(sys.argv[1]);d.mkdir(exist_ok=True,parents=True);s=pathlib.Path(sys.argv[2]).read_bytes();lines=s.decode().splitlines()[5000:21000]
t=pa.table({'source':lines,'ordinal':list(range(len(lines)))})
rows=[]
for name,codec,page in [('lz4-small','lz4',4096),('lz4-wide','lz4',65536),('brotli-small','brotli',8192),('lz4-1m','lz4',1048576)]:
 if name=='lz4-1m':
  all_lines=s.decode().splitlines()[10000:100000]
  t=pa.table({'source':all_lines,'ordinal':list(range(len(all_lines)))})
  lines=all_lines
 p=d/(name+'.parquet')
 kw=dict(compression=codec,use_dictionary=False,data_page_size=page,write_batch_size=64,row_group_size=len(lines),data_page_version='1.0')
 if codec=='brotli':kw['compression_level']=5
 pq.write_table(t,p,**kw);assert pq.read_table(p).equals(t)
 rows.append(dict(name=name,codec=codec,page=page,bytes=p.stat().st_size,rows=len(lines),sha256=hashlib.sha256(p.read_bytes()).hexdigest(),source_sha256=hashlib.sha256(s).hexdigest(),pyarrow=pa.__version__))
 print(rows[-1])
(d/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
