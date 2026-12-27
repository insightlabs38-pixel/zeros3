import pathlib,sys,json,hashlib
import pyarrow as pa,pyarrow.parquet as pq
s=pathlib.Path(sys.argv[1]).read_bytes();d=pathlib.Path(sys.argv[2]);d.mkdir(exist_ok=True,parents=True);lines=s.decode().splitlines()
rows=[]
for name,codec,n,page,v in [('zstd-v1-4k','zstd',16000,4096,'1.0'),('zstd-v2-64k','zstd',16000,65536,'2.0'),('zstd-v1-1m','zstd',90000,1048576,'1.0'),('zstd-v2-256k','zstd',90000,262144,'2.0'),('snappy-v1','snappy',16000,65536,'1.0')]:
    ss=lines[10000:10000+n];t=pa.table({'text':ss,'nullable':[None if i%17==0 else x for i,x in enumerate(ss)]})
    p=d/(name+'.parquet');pq.write_table(t,p,compression=codec,use_dictionary=False,data_page_size=page,row_group_size=len(ss),write_batch_size=64,data_page_version=v)
    assert pq.read_table(p).equals(t)
    b=p.read_bytes();rows.append(dict(name=p.name,size=len(b),sha256=hashlib.sha256(b).hexdigest(),source=hashlib.sha256(s).hexdigest(),codec=codec,rows=len(ss),page=page,producer=pa.__version__))
(d/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
