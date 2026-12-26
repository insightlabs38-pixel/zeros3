import lance,pyarrow as pa,pathlib,hashlib
from lance import Blob,blob_field,blob_array
p=pathlib.Path(__file__).parent/'data';f=p/'external-owned-source.bin';payload=bytes(range(256))*64;f.write_bytes(payload)
schema=pa.schema([pa.field('id',pa.int64()),blob_field('blob',nullable=False,inline_size_threshold=64,dedicated_size_threshold=2048)])
t=pa.table({'id':[1,2,3],'blob':blob_array([b'abcd',Blob(uri=f.as_uri(),position=17,size=998),b''])},schema=schema)
ds=lance.write_dataset(t,p/'external-table',data_storage_version='2.2',allow_external_blob_outside_bases=True)
a=ds.scanner(columns=['id','blob'],blob_handling='all_descriptions',with_row_address=True).to_table();print(a.to_pylist())
for i in range(3):
 b=ds.take_blobs('blob',indices=[i])[0]
 try:raw=b.read();print(i,len(raw),hashlib.sha256(raw).hexdigest());assert raw==[b'abcd',payload[17:1015],b''][i]
 finally:b.close()
