from pathlib import Path
import hashlib, json, pyarrow as pa, pyarrow.parquet as pq, sys
out=Path(sys.argv[1]); out.mkdir(exist_ok=True)
src=Path(sys.argv[2])
data=[]
for file in (src/'data/Apache_2k.log',src/'data/HDFS_2k.log',src/'hold-data/Linux_2k.log'):
    lines=file.read_text(errors='replace').splitlines()
    for i,line in enumerate(lines):
        data.append((file.stem,i,line,len(line),line.split(' ',1)[0]))
table=pa.table(dict(source=[x[0] for x in data], seq=[x[1] for x in data], text=[x[2] for x in data], length=[x[3] for x in data], prefix=[x[4] for x in data]))
for name,t,c,d,page in [('small-lz4',table.slice(0,96),'lz4',True,1024),('large-lz4',table,'lz4',True,8192),('plain-lz4',table,'lz4',False,32768),('small-brotli',table.slice(0,96),'brotli',True,1024),('large-brotli',table,'brotli',True,8192),('snappy',table,'snappy',True,8192),('mixed',table,{'source':'lz4','seq':'lz4','text':'brotli','length':'lz4','prefix':'brotli'},True,8192)]:
    f=out/(name+'.parquet')
    pq.write_table(t,f,compression=c,use_dictionary=d,data_page_size=page,row_group_size=512,data_page_version='1.0',compression_level=6 if c=='brotli' else None)
    assert pq.read_table(f).equals(t)
    print(name,f.stat().st_size,hashlib.sha256(f.read_bytes()).hexdigest(),sorted({pq.ParquetFile(f).metadata.row_group(i).column(j).compression for i in range(pq.ParquetFile(f).metadata.num_row_groups) for j in range(t.num_columns)}))
print('producer',pa.__version__,'rows',len(data))
for p in (src/'data/Apache_2k.log',src/'data/HDFS_2k.log',src/'hold-data/Linux_2k.log'):
    print('source',p,hashlib.sha256(p.read_bytes()).hexdigest())
