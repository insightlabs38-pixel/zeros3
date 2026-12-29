"""Independent page-index-limited Parquet semantics with unmodified selected pages."""
import hashlib, json, pathlib, random, struct, sys
import pyarrow as pa,pyarrow.parquet as pq
from fastparquet import cencoding
sha=lambda b:hashlib.sha256(b).hexdigest()
def table_sha(t):
 s=pa.BufferOutputStream();t=t.combine_chunks()
 with pa.ipc.new_stream(s,t.schema)as w:w.write_table(t)
 return sha(s.getvalue().to_pybytes())
def union(rows):
 out=[]
 for a,b in sorted(rows):
  if out and a<=out[-1][1]:out[-1]=(out[-1][0],max(b,out[-1][1]))
  else:out.append((a,b))
 return out
class Guard:
 def __init__(self,raw=None,parts=None):self.raw=raw;self.parts=parts;self.trace=[]
 def read(self,a,n):
  b=a+n;assert a>=0 and n>=0
  self.trace.append((a,b))
  if self.raw is not None:
   v=self.raw[a:b];assert len(v)==n;return v
  for x,y,v in self.parts:
   if x<=a and b<=y:return v[a-x:b-x]
  raise IOError(f'unproved physical range {a}:{b}')
def footer(reader,size):
 end=reader.read(size-8,8);assert end[4:]==b'PAR1';n=struct.unpack('<I',end[:4])[0]
 assert reader.read(0,4)==b'PAR1';return reader.read(size-n-8,n)
def select(reader,meta,g,c,a,b):
 rg=meta.row_groups[g];cc=rg.columns[c];cm=cc.meta_data
 assert cc.offset_index_offset is not None
 rawidx=reader.read(cc.offset_index_offset,cc.offset_index_length)
 ix=cencoding.ThriftObject.from_buffer(rawidx,'OffsetIndex').page_locations
 assert ix[0].first_row_index==0
 jj=[j for j,x in enumerate(ix) if x.first_row_index<b and (ix[j+1].first_row_index if j+1<len(ix) else rg.num_rows)>a]
 assert jj and jj==list(range(jj[0],jj[-1]+1))
 first=ix[jj[0]].first_row_index;last=ix[jj[-1]+1].first_row_index if jj[-1]+1<len(ix) else rg.num_rows
 d=cm.dictionary_page_offset
 dictionary=None if d is None else reader.read(d,cm.data_page_offset-d)
 pages=[reader.read(ix[j].offset,ix[j].compressed_page_size)for j in jj]
 return first,last,dictionary,pages,len(rawidx),cm.total_compressed_size
def projected(meta,g,c,first,last,dictionary,pages):
 rg=meta.row_groups[g];cc=rg.columns[c];cm=cc.meta_data
 body=bytearray(b'PAR1');unc=0;rows=0
 def add(blob,dict_page=False):
  nonlocal unc,rows
  h=cencoding.ThriftObject.from_buffer(blob,'PageHeader');hb=h.to_bytes()
  assert blob.startswith(hb) and len(blob)==len(hb)+h.compressed_page_size
  if dict_page:assert h.type==2
  else:
   assert h.type==3;d=h.data_page_header_v2;assert d.repetition_levels_byte_length==0 and d.num_values==d.num_rows
   rows+=d.num_rows
  unc+=len(hb)+h.uncompressed_page_size;body.extend(blob)
 if dictionary is not None:add(dictionary,True)
 doff=len(body)
 for page in pages:add(page)
 assert rows==last-first
 cm.dictionary_page_offset=4 if dictionary is not None else None
 cm.data_page_offset=doff;cm.num_values=rows;cm.total_compressed_size=len(body)-4;cm.total_uncompressed_size=unc
 cm.statistics=None;cm.encoding_stats=None;cm.bloom_filter_offset=None
 cc.file_offset=4;cc.column_index_offset=None;cc.column_index_length=None;cc.offset_index_offset=None;cc.offset_index_length=None
 rg.columns=[cc];rg.num_rows=rows;rg.total_byte_size=unc;rg.total_compressed_size=len(body)-4;rg.file_offset=4;rg.ordinal=0;rg.sorting_columns=None
 root=meta.schema[0];leaf=meta.schema[c+1];root.num_children=1;meta.schema=[root,leaf];meta.row_groups=[rg];meta.num_rows=rows;meta.key_value_metadata=None
 if meta.column_orders is not None:meta.column_orders=[meta.column_orders[c]]
 foot=meta.to_bytes();body.extend(foot);body.extend(struct.pack('<I',len(foot)));body.extend(b'PAR1')
 return bytes(body)
def run(pins,base):
 result=[]
 for pin in pins:
  raw=(base/pin['file']).read_bytes();assert sha(raw)==pin['sha']
  stock=pq.ParquetFile(pa.BufferReader(raw));size=len(raw)
  for g in range(stock.metadata.num_row_groups):
   nr=stock.metadata.row_group(g).num_rows
   for a,n in [(0,128),(1000,128),(4090,128),(nr-129,128),(2030,512)]:
    b=a+n
    for cs in [(0,4,8,15),tuple(sorted(random.Random(g*10000+a).sample(range(pin['cols']),8)))]:
     source=Guard(raw=raw);foot=footer(source,size);meta=cencoding.ThriftObject.from_buffer(foot,'FileMetaData')
     rows=[];selected=full=idx=0
     for c in cs:
      x,y,d,pages,i,f=select(source,meta,g,c,a,b);selected+=sum(map(len,pages))+(0 if d is None else len(d));idx+=i;full+=f
      rows.append((x,y))
     parts=[(x,y,raw[x:y])for x,y in union(source.trace)]
     # Only selected verified source intervals, exact footer and OffsetIndex;
     # independently rerun the plan and project one column at a time.
     guard=Guard(parts=parts);fraw=footer(guard,size);assert fraw==foot
     arr=[];names=[];projected_bytes=0
     for c in cs:
      m=cencoding.ThriftObject.from_buffer(fraw,'FileMetaData')
      name=m.schema[c+1].name.decode("utf-8");names.append(name)
      first,last,d,pages,_,_=select(guard,m,g,c,a,b)
      container=projected(m,g,c,first,last,d,pages);projected_bytes+=len(container)
      tbl=pq.ParquetFile(pa.BufferReader(container)).read();v=tbl.column(0).slice(a-first,n)
      assert len(v)==n;arr.append(v)
     got=pa.table(arr,names=names)
     want=stock.read_row_group(g,columns=names,use_threads=False).slice(a,n)
     assert got.equals(want), (pin['file'],g,a,cs)
     assert guard.trace==source.trace
     result.append(dict(file=pin['file'],group=g,start=a,rows=n,columns=list(cs),value_sha=table_sha(got),source_bytes=sum(y-x for x,y,v in parts),footer=len(foot)+12,index_bytes=idx,selected_data=selected,full_chunks=full,projected_container_bytes=projected_bytes,source_ranges=[dict(offset=x,length=y-x,sha=sha(v))for x,y,v in parts],page_intervals=rows))
 return result
if __name__=='__main__':print(json.dumps(run(json.load(open(sys.argv[1])),pathlib.Path(sys.argv[2])),sort_keys=True,separators=(',',':')))
