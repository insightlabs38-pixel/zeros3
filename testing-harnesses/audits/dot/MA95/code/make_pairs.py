"""Small original-dataset-derived Parquet histories differing by one float word."""
import hashlib,pathlib,sys
import numpy as np,pyarrow as pa,pyarrow.parquet as pq
src,out=map(pathlib.Path,sys.argv[1:]);out.mkdir(parents=True,exist_ok=True)
n=131069; i=np.arange(n,dtype=np.int32)
from_real=lambda p:np.fromfile(src/p,dtype='<u8')[:n].copy()
d=from_real('yellow24-trip_distance.f64')
f=from_real('yellow24-fare_amount.f64')
assert len(d)==len(f)==n
def make(a,b,codec,tag):
 t=pa.table({'distance':pa.array(a.view('<f8'),mask=(i%41==0)), 'fare':pa.array(b.view('<f8')),
             'id':pa.array((i*100019)^(i>>15)), 'lane':pa.array(((i*7+13) % 1631).astype(np.int64)),
             'metatag':pa.array([f'object/{j%503:03x}/'+('f'*int(j%37)) if j%47 else None for j in i])})
 p=out/(tag+'.parquet')
 pq.write_table(t,p,compression=codec,use_dictionary=False,data_page_version='2.0',write_batch_size=256,
     data_page_size=65536,row_group_size=32769)
 assert pq.read_table(p).equals(t)
 print(p.name,p.stat().st_size,hashlib.sha256(p.read_bytes()).hexdigest(),sep='\t')
for codec in ('NONE','SNAPPY'):
 make(d,f,codec,'base-'+codec)
 changed=d.copy(); changed[len(d)//2]^=np.uint64(1)
 assert np.count_nonzero(d!=changed)==1
 make(changed,f,codec,'edit-'+codec)
