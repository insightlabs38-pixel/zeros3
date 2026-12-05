import pathlib, sys
import numpy as np, pyarrow as pa, pyarrow.parquet as pq
d=pathlib.Path(sys.argv[1]);d.mkdir(exist_ok=True,parents=True)
a=np.arange(4097,dtype=np.int32)
cols={f'x{i:02d}':pa.array((a*10009+i*17011)^(a>>4),mask=((a+i)%29==0)) for i in range(32)}
t=pa.table(cols)
q=d/'arrow-32x4097-64page-snappy.parquet'
pq.write_table(t,q,compression='snappy',data_page_version='2.0',use_dictionary=False,write_batch_size=64,data_page_size=256,row_group_size=1025,write_statistics=False)
assert pq.read_table(q).equals(t)
print(q.name,q.stat().st_size)
