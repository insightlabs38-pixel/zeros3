"""Generate real non-repeating nested definition levels to exercise widths 2–4."""
import hashlib,pathlib,sys
import numpy as np, pyarrow as pa, pyarrow.parquet as pq
p=pathlib.Path(sys.argv[1]);n=70013
i=np.arange(n,dtype=np.int32);out={}
for depth in (1,3,7):
    data=pa.array((i*31)^(i>>4),mask=i%41==0)
    for k in range(depth):
        mask=pa.array(((i*(13+k*2)+k*11)%(97+k*19)) < 5+k)
        data=pa.StructArray.from_arrays([data],names=[f'level{k}'],mask=mask)
    out[f'd{depth}']=data
t=pa.table(out)
for version,codec in [('1.0','NONE'),('2.0','SNAPPY')]:
    q=p/f'levels-{version}-{codec}.parquet'
    pq.write_table(t,q,data_page_version=version,compression=codec,use_dictionary=False,row_group_size=40009,write_batch_size=256,data_page_size=65536)
    assert pq.read_table(q).equals(t)
    f=pq.ParquetFile(q)
    print(q.name,q.stat().st_size,hashlib.sha256(q.read_bytes()).hexdigest(),
          [f.schema.column(j).max_definition_level for j in range(len(f.schema))],sep='\t')
