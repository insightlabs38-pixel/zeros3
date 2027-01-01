from pathlib import Path
import hashlib,json,struct
import thriftpy2
from thriftpy2.transport import TMemoryBuffer
from thriftpy2.protocol import TCompactProtocolFactory
root=Path(__file__).resolve().parents[2]
spec=thriftpy2.load('/tmp/zs5080-parquet.thrift',module_name='parquet5082_thrift')
def decode(tp,b):
 x=tp();x.read(TCompactProtocolFactory().get_protocol(TMemoryBuffer(b)));return x
for case in ('iceberg_v3_variant_multipage','iceberg_v3_variant_one_row_pages'):
 p=next((root/'fixtures/impala5076'/case).rglob('*.parquet'));b=p.read_bytes();n=struct.unpack('<I',b[-8:-4])[0];m=decode(spec.FileMetaData,b[-8-n:-8]);groups=[]
 for g in m.row_groups:
  cols=[]
  for c in g.columns:
   md=c.meta_data;path=md.path_in_schema
   if len(path)!=2 or path[0] not in ('v','v2') or path[1] not in ('metadata','value'):continue
   a,z=c.offset_index_offset,c.offset_index_length;assert a is not None and z is not None and a+z<=len(b)
   oi=decode(spec.OffsetIndex,b[a:a+z]);loc=oi.page_locations
   assert loc and loc[0].first_row_index==0
   pages=[]
   for i,l in enumerate(loc):
    rows=(loc[i+1].first_row_index if i+1<len(loc) else g.num_rows)-l.first_row_index
    assert rows>0 and l.compressed_page_size>0 and l.offset+l.compressed_page_size<=len(b)
    if i>0:assert l.offset==loc[i-1].offset+loc[i-1].compressed_page_size
    pages.append(dict(offset=l.offset,size=l.compressed_page_size,first=l.first_row_index,rows=rows))
   cols.append(dict(path=path,index_offset=a,index_size=z,index_sha=hashlib.sha256(b[a:a+z]).hexdigest(),dictionary=md.dictionary_page_offset,data=md.data_page_offset,chunk_bytes=md.total_compressed_size,pages=pages))
  groups.append(dict(rows=g.num_rows,columns=cols))
 print(json.dumps(dict(path=str(p.relative_to(root)),sha256=hashlib.sha256(b).hexdigest(),bytes=len(b),groups=groups),sort_keys=True))
