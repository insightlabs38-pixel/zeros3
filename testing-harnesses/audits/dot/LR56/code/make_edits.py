"""Native insertion/delete/append histories over the existing honest MA95 Arrow file."""
import hashlib,pathlib,sys
import pyarrow as pa,pyarrow.parquet as pq
p,d=map(pathlib.Path,sys.argv[1:]);d.mkdir(parents=True,exist_ok=True)
src=pq.read_table(p);n=len(src);mid=n//2+113
ed={
  'insert':pa.concat_tables([src.slice(0,mid),src.slice(mid-113,13),src.slice(mid)]),
  'delete':pa.concat_tables([src.slice(0,mid),src.slice(mid+17)]),
  'append':pa.concat_tables([src,src.slice(119,67)]),
}
for k,t in ed.items():
 q=d/f'{k}-SNAPPY.parquet'
 pq.write_table(t,q,compression='snappy',use_dictionary=False,data_page_version='2.0',
                write_batch_size=256,data_page_size=65536,row_group_size=32769)
 assert pq.read_table(q).equals(t)
 print(q.name,len(t),q.stat().st_size,hashlib.sha256(q.read_bytes()).hexdigest(),sep='\t')
