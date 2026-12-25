from pathlib import Path
import hashlib,sys
import pyarrow as pa,pyarrow.parquet as pq
root=Path(sys.argv[1]);out=Path(sys.argv[2]);lines=[]
for name in ["data/Apache_2k.log","data/HDFS_2k.log","hold-data/Linux_2k.log"]:
 p=root/name; print(name,hashlib.sha256(p.read_bytes()).hexdigest()); lines.extend(p.read_bytes().splitlines())
tab=pa.table({"body":pa.array(lines,type=pa.binary()),"prefix":pa.array([x.split(b' ',1)[0] for x in lines],type=pa.binary()),"seq":pa.array(range(len(lines)),type=pa.int64())})
for version in ("1.0","2.0"):
 for codec in ("NONE","snappy","zstd"):
  f=out/(f"v{version}-{codec}.parquet")
  pq.write_table(tab,f,use_dictionary=True,compression=codec,data_page_version=version,data_page_size=8192,row_group_size=1024,write_page_checksum=True)
  assert pq.read_table(f).equals(tab); print(f.name,f.stat().st_size,hashlib.sha256(f.read_bytes()).hexdigest())
