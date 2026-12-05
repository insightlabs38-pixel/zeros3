"""Held-out rows from the untouched LR52 NYC publication, not synthetic pages."""
from pathlib import Path
import sys
import hashlib
import pyarrow as pa
import pyarrow.parquet as pq

src,out=map(Path,sys.argv[1:3])
out.mkdir(parents=True,exist_ok=True)
p=pq.ParquetFile(src)
cols=p.schema_arrow.names
# Restrict to the first ordinary published records while leaving source order.
# Select fixed-width conventional value columns to avoid changing unsupported nested policies.
include=[name for name in cols if name in {'VendorID','trip_distance','fare_amount','total_amount','tpep_pickup_datetime','payment_type','PULocationID','DOLocationID'}]
b=next(p.iter_batches(batch_size=32768,columns=include))
t=pa.Table.from_batches([b])
for lane,sz,rg in [('small',2048,8192),('large',65536,32768)]:
    target=out/f'nyc-yellow-zstd-{lane}.parquet'
    pq.write_table(t,target,row_group_size=rg,data_page_size=sz,write_batch_size=256,
        use_dictionary=True,compression='zstd',compression_level=5,write_page_index=True,write_page_checksum=True)
    print(target.name, target.stat().st_size, hashlib.file_digest(target.open('rb'),'sha256').hexdigest())
body=b.serialize().to_pybytes()
frame=pa.Codec('zstd',compression_level=5).compress(body).to_pybytes()
for name,data in [('nyc-frame.raw',body),('nyc-frame.zst',frame)]:
    (out/name).write_bytes(data)
    print(name,len(data),hashlib.sha256(data).hexdigest())
