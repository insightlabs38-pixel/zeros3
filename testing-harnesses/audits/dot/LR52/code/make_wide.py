"""Produce complete physical Parquet fixtures; no subsequent edits to files."""
from pathlib import Path
import hashlib, sys
import numpy as np
import pyarrow as pa, pyarrow.parquet as pq

out=Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
for width,n,rg,pages,codec in [
    (24,16384,4096,True,'snappy'),
    (256,4096,256,True,'snappy'),
    (1024,2048,256,True,'snappy'),
    (1024,2048,256,False,'snappy'),
    (1024,2048,2048,True,'zstd'),
]:
    t=np.arange(n,dtype=np.int32)
    pool=[]
    for c in range(16):
        if c%7==0:
            pool.append(pa.array(["region-"+str((int(i)//128+c)%17) for i in t],mask=(t%97==0)))
        else:
            pool.append(pa.array((t*((c%4)+1)+c) % (256+17*c),mask=((t+c)%41==0)))
    table=pa.Table.from_arrays([pool[i%len(pool)] for i in range(width)], names=[f"column_{i:04d}" for i in range(width)])
    name=f"arrow-{width}w-{rg}rg-{int(pages)}idx-{codec}.parquet"
    p=out/name
    pq.write_table(table,p,row_group_size=rg,write_page_index=pages,write_page_checksum=True,compression=codec,
                   data_page_size=8192,write_batch_size=128,use_dictionary=True)
    f=pq.ParquetFile(p)
    assert f.metadata.num_rows==n and f.metadata.num_columns==width
    print(name,f.metadata.num_row_groups,p.stat().st_size,hashlib.file_digest(p.open('rb'),'sha256').hexdigest())
