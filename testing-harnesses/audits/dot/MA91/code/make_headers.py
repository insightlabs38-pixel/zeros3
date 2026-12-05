"""Legitimate long physical PageHeaders from public Go release bytes (Arrow V1 stats)."""
from pathlib import Path
import hashlib,sys,tarfile
import pyarrow as pa, pyarrow.parquet as pq

p=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
body=bytearray()
with tarfile.open(p,'r|gz') as tf:
    for m in tf:
        if not m.isfile() or not m.name.endswith(('.go','.txt','.md')) or m.size>680000:continue
        body.extend(tf.extractfile(m).read())
        if len(body)>4200000:break
assert len(body)>4000000
for codec,sz in [('none',619),('snappy',1800)]:
    chunks=[bytes(body[i:i+sz]) for i in range(0,len(body),sz)]
    t=pa.table({'originalBytes':pa.array(chunks,type=pa.binary())})
    path=out/f'go-long-header-{codec}.parquet'
    pq.write_table(t,path,use_dictionary=False,compression=codec,data_page_version='1.0',
        write_statistics=True,write_page_index=False,data_page_size=65536,write_batch_size=32,
        row_group_size=1024)
    print(path.name,len(chunks),path.stat().st_size,hashlib.file_digest(path.open('rb'),'sha256').hexdigest())
# Alternate short and long authentic source excerpts within every group.
mixed=[]
offset=0
while offset<len(body):
    phase=(len(mixed)//67)%3
    step=(73,1100,151)[phase]
    mixed.append(bytes(body[offset:offset+step]))
    offset+=step
t=pa.table({'originalBytes':pa.array(mixed,type=pa.binary())})
path=out/'go-long-header-mixed.parquet'
pq.write_table(t,path,use_dictionary=False,compression='snappy',data_page_version='1.0',
    write_statistics=True,write_page_index=False,data_page_size=32768,write_batch_size=32,
    row_group_size=1024)
print(path.name,len(mixed),path.stat().st_size,hashlib.file_digest(path.open('rb'),'sha256').hexdigest())
