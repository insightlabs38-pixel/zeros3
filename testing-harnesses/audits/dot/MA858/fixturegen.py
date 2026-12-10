from pathlib import Path
import sys
import hashlib
import numpy as np
import pyarrow as pa
import pyarrow.parquet as pq
assert pa.__version__=="21.0.0"
print("fixture generator",sys.version.split()[0],np.__version__,pa.__version__)
d=Path(__file__).resolve().parent/"data"
rows=12288
rng=np.random.Generator(np.random.PCG64(78621))
t=np.arange(rows,dtype=np.int64)
fields={}
for i in range(6):
    fields[f'i{i}']=pa.array(((t*(17+2*i))+(t//(10+i))**2)%200003,type=pa.int64())
    fields[f'f{i}']=pa.array(rng.integers(-100000,100000,rows).astype(np.float64)/32768,type=pa.float64())
    fields[f's{i}']=pa.array([f"segment_{(j//(37+i))%97:03d}/value_{(j*(11+i))%131:03d}" for j in range(rows)])
tab=pa.table(fields)
for name,codec in (("wide_snappy","snappy"),("wide_zstd","zstd"),("wide_plain","none")):
    out=d/(name+".parquet")
    pq.write_table(tab,out,row_group_size=128,compression=codec,data_page_size=4096,use_dictionary=True,write_statistics=True,data_page_version="1.0",version="1.0")
    p=pq.ParquetFile(out)
    b=out.read_bytes()
    print(name,codec,out.stat().st_size,p.metadata.num_row_groups,len(fields),hashlib.sha256(b).hexdigest())
