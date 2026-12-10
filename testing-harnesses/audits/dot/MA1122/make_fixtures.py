from pathlib import Path
import pyarrow as pa
import pyarrow.parquet as pq
p=Path(__file__).resolve().parent/'fixtures'
def write(cols,rows,codec,page_version,nullable,dictionary):
    names=[f"C{c:04d}" for c in range(cols)]
    arrays=[pa.array([None if nullable and (r*7+c*11)%31==0 else ((r*31+c*41+((r>>3)^c))&1023) for r in range(rows)],type=pa.int32()) for c in range(cols)]
    t=pa.Table.from_arrays(arrays,names=names)
    pq.write_table(t,p/f'c{cols}-{codec}.parquet',compression=codec,use_dictionary=dictionary,data_page_version=page_version,
        row_group_size=512,data_page_size=4096,write_batch_size=128,write_statistics=False,store_schema=False)
print(pa.__version__)
write(512,1024,"snappy","1.0",True,True)
write(768,1024,"none","2.0",True,False)
write(12,1024,"snappy","1.0",True,True)
