import hashlib,sys
from pathlib import Path
import pyarrow as pa, pyarrow.parquet as pq
root=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
schema=pa.schema([pa.field("seq",pa.int64(),nullable=False),pa.field("length",pa.int32(),nullable=False),pa.field("signed_hash",pa.int64(),nullable=False),pa.field("signed_hash32",pa.int32(),nullable=False)])
for source in ("data/Apache_2k.log","data/HDFS_2k.log","hold-data/Linux_2k.log"):
 p=root/source;lines=p.read_bytes().splitlines();print("source",source,hashlib.sha256(p.read_bytes()).hexdigest())
 vals=[hashlib.sha256(x).digest() for x in lines]
 tab=pa.Table.from_arrays([pa.array(range(len(lines)),type=pa.int64()),pa.array([len(x) for x in lines],type=pa.int32()),pa.array([int.from_bytes(x[:8],"little",signed=True) for x in vals],type=pa.int64()),pa.array([int.from_bytes(x[:4],"little",signed=True) for x in vals],type=pa.int32())],schema=schema)
 for codec in ("NONE","snappy","zstd"):
  f=out/(p.stem+"-"+codec+".parquet")
  pq.write_table(tab,f,compression=codec,use_dictionary=False,column_encoding="DELTA_BINARY_PACKED",data_page_version="2.0",row_group_size=513,data_page_size=4096,write_page_checksum=True)
  assert pq.read_table(f).equals(tab)
  print(f.name,f.stat().st_size,hashlib.sha256(f.read_bytes()).hexdigest(),[pq.ParquetFile(f).metadata.row_group(0).column(i).encodings for i in range(4)])
  # Exact column bytes independently obtained through the real producer/reader.
 for c in schema.names:
  arr=tab[c].combine_chunks().to_pylist()
  width=8 if schema.field(c).type==pa.int64() else 4
  v=b"".join(x.to_bytes(width,"little",signed=True) for x in arr)
  (out/(p.stem+"-"+c+".raw")).write_bytes(v)
print("pyarrow",pa.__version__)
