from pathlib import Path
import numpy as np, pyarrow as pa, pyarrow.parquet as pq
p = Path(__file__).resolve().parent
out = p/'fixtures'
assert pa.__version__ == '22.0.0'
assert np.__version__ == '2.3.5'
n=196608
r=np.random.default_rng(13518)
i=np.arange(n)
names=['h','x','y','v']
ar=[
 pa.array(((i%1024)/16).astype(np.float16), mask=((i//512)%7==2)),
 pa.array((r.normal(0,3,n)*100).astype(np.float32), mask=(i%53==8)),
 pa.array((np.sin(i*.0003)+(i%13)*.03125).astype(np.float64), mask=((i//32)%17==8)),
 pa.array((i//3).astype(np.int32), mask=(i%17==3)),
]
table=pa.Table.from_arrays(ar,names=names)
q=p.parent/'ma863'/'data'/'wide_plain.parquet'
h=pq.read_table(q)
fields=[f.name for f in h.schema if pa.types.is_float32(f.type) or pa.types.is_float64(f.type) or pa.types.is_int32(f.type) or pa.types.is_int64(f.type)]
assert fields, 'holdout needs typed columns'
h=h.select(fields)
for name,t,cols,codec,version,page in [
 ('wide-v1-none',table,names,'NONE','1.0',32768),
 ('wide-v2-snappy',table,names,'SNAPPY','2.0',32768),
 ('real-column-holdout',h,fields,'SNAPPY','2.0',8192),
]:
 path=out/(name+'.parquet')
 pq.write_table(t,path,compression=codec,use_dictionary=False,use_byte_stream_split=cols,
     data_page_version=version,row_group_size=32768,data_page_size=page,write_batch_size=512)
 f=pq.ParquetFile(path)
 assert any('BYTE_STREAM_SPLIT' in f.metadata.row_group(0).column(j).encodings for j in range(f.metadata.num_columns)),name
 print(name, path.stat().st_size,f.metadata.num_rows,f.metadata.num_columns)
