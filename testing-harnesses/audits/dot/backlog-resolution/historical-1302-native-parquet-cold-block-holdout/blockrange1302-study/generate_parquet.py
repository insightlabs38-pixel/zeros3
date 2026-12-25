import pathlib, sys, hashlib
import pyarrow as pa
import pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]); paths=[pathlib.Path(p) for p in sys.argv[2:]]
rows=[]
for p in paths:
 raw=p.read_bytes()
 print(p.name,len(raw),hashlib.sha256(raw).hexdigest())
 for i,line in enumerate(raw.decode('utf8').splitlines()):
  rows.append((p.name,i,line,len(line.encode()),len(line)-len(line.lstrip()),len(line.split())))
cols=list(zip(*rows))
t=pa.table(dict(file=pa.array(cols[0]),line=pa.array(cols[1],type=pa.int32()),text=pa.array(cols[2]),bytes=pa.array(cols[3],type=pa.int32()),indent=pa.array(cols[4],type=pa.int16()),tokens=pa.array(cols[5],type=pa.int16())))
for codec in ['NONE','ZSTD']:
 out=root/('source_rows_'+codec.lower()+'.parquet')
 pq.write_table(t,out,compression=codec,use_dictionary=False,row_group_size=2048,data_page_size=16384,write_statistics=True)
 actual=pq.read_table(out)
 assert actual.equals(t)
 data=out.read_bytes(); print(out.name,len(data),hashlib.sha256(data).hexdigest(),len(rows),pa.__version__)
