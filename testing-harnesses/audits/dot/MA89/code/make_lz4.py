from pathlib import Path
import sys,hashlib
import pyarrow as pa, pyarrow.parquet as pq

source,out=map(Path,sys.argv[1:3])
out.mkdir(parents=True,exist_ok=True)
p=pq.ParquetFile(source)
names=['VendorID','tpep_pickup_datetime','tpep_dropoff_datetime','trip_distance','fare_amount','total_amount']
b=next(p.iter_batches(batch_size=196608,columns=names))
t=pa.Table.from_batches([b])
for lane,size in [('small',32768),('large',1<<20)]:
    dst=out/f'nyc-lz4-{lane}.parquet'
    pq.write_table(t,dst,compression='lz4',data_page_size=size,row_group_size=196608,
        use_dictionary=False,write_statistics=True,write_page_index=True,write_batch_size=1024)
    print(dst.name,dst.stat().st_size,hashlib.file_digest(dst.open('rb'),'sha256').hexdigest())
