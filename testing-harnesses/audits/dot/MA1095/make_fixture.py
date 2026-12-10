from pathlib import Path
import numpy as np
import pyarrow as pa
import pyarrow.parquet as pq
assert pa.__version__ == '22.0.0'
assert np.__version__ == '2.3.5'
p=Path(__file__).resolve().parent
n=24576
i=np.arange(n,dtype=np.int64)
r=np.random.default_rng(995552)
tab=pa.table({
    'wide':pa.array((i%1024).astype(np.int32),mask=((i//257)%7==0)),
    'mixed':pa.array((i%313+(i%156==0)*r.integers(0,5281,n)).astype(np.int32),mask=(i%31==0)),
    'continuous':pa.array((np.sin(i/33.)+np.cos(i/173.)).astype(np.float64),mask=(i%11==0)),
    'names':pa.array([f"archive/{j%977:05d}/{(17*j)%12359:05d}" if j%71 else None for j in range(n)]),
})
q=p/'fixture'/'v2-brotli.parquet'
pq.write_table(tab,q,compression='BROTLI',compression_level=5,use_dictionary=False,data_page_version='2.0',
               row_group_size=4096,data_page_size=16384,write_batch_size=512)
f=pq.ParquetFile(q)
assert all(f.metadata.row_group(0).column(j).compression=='BROTLI' for j in range(f.metadata.num_columns))
print(f.metadata.num_rows,f.metadata.num_columns,q.stat().st_size)
