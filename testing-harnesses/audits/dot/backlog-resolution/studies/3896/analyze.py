"""Exact metadata reuse across actual Parquet generations."""
import hashlib,io,json,pathlib,sys,random,struct
import pyarrow as pa, pyarrow.parquet as pq
pins=json.load(open(sys.argv[1]))
sha=lambda b:hashlib.sha256(b).hexdigest()
def canonical(t):
 s=pa.BufferOutputStream()
 with pa.ipc.new_stream(s,t.schema) as w:w.write_table(t)
 return sha(s.getvalue().to_pybytes())
def union(rows):
 out=[]
 for a,b in sorted(rows):
  if out and a<=out[-1][1]:out[-1]=(out[-1][0],max(b,out[-1][1]))
  else:out.append((a,b))
 return out
class Source(io.RawIOBase):
 def __init__(self,size,raw=None,pieces=None):
  super().__init__();self.size=size;self.raw=raw;self.pieces=pieces;self.pos=0;self.trace=[]
 def readable(self):return True
 def seekable(self):return True
 def tell(self):return self.pos
 def seek(self,offset,whence=io.SEEK_SET):
  p=offset if whence==io.SEEK_SET else self.pos+offset if whence==io.SEEK_CUR else self.size+offset if whence==io.SEEK_END else -1
  if p<0:raise ValueError('negative seek')
  self.pos=p;return p
 def read(self,n=-1):
  a=self.pos;b=self.size if n<0 else min(self.size,a+n);b=max(a,b)
  self.pos=b
  if a>=self.size or b==a:return b''
  self.trace.append((a,b))
  if self.raw is not None:return self.raw[a:b]
  for lo,hi,data in self.pieces:
   if lo<=a and b<=hi:return data[a-lo:b-lo]
  raise OSError(f'read outside selected verified intervals: {a}:{b}')
def pieces(raw,rows):return [(a,b,raw[a:b]) for a,b in union(rows)]
f=pins[0];raw=pathlib.Path(f['path']).read_bytes();assert sha(raw)==f['sha']
table=pq.ParquetFile(pa.BufferReader(raw)).read()
# Keep width moderate; same real source-derived values, actual producer.
table=table.select(table.column_names[:32])
def produce(t,stats):
 sink=pa.BufferOutputStream();pq.write_table(t,sink,row_group_size=128,use_dictionary=False,compression=None,write_statistics=stats,data_page_version='2.0',version='2.6')
 b=sink.getvalue().to_pybytes();p=pq.ParquetFile(pa.BufferReader(b));assert p.read().equals(t)
 return b,p
column=table.column(0).to_pylist()
pair=None
for i in range(128):
 for j in range(i+1,128):
  if column[i] is not None and column[j] is not None and column[i]!=column[j] and len(column[i].encode())==len(column[j].encode()):
   pair=(i,j);break
 if pair:break
assert pair
i,j=pair
swapped=list(column);swapped[i],swapped[j]=swapped[j],swapped[i]
longer=list(column);longer[i]+=' longer-actual-value'
changed=table.set_column(0,table.schema.field(0),pa.array(swapped,type=pa.string()))
long=table.set_column(0,table.schema.field(0),pa.array(longer,type=pa.string()))
renamed=table.rename_columns(['other000']+table.column_names[1:])
append=pa.concat_tables([table,table.slice(0,1)])
cases={'same':table,'swap':changed,'long':long,'rename-same-length':renamed,'append':append}
report=[]
def footer(b,p):return b[len(b)-8-p.metadata.serialized_size:]
def guarded_metadata(b,p):
 f=len(b)-8-p.metadata.serialized_size
 actual=Source(len(b),raw=b);m=pq.ParquetFile(actual,pre_buffer=False,buffer_size=0).metadata
 g=Source(len(b),pieces=pieces(b,actual.trace));result=pq.ParquetFile(g,pre_buffer=False,buffer_size=0).metadata
 assert result.equals(m)
 return result,sum(y-x for x,y in union(actual.trace))
for stats in (True,False):
 base,bp=produce(table,stats);bm,base_charge=guarded_metadata(base,bp);base_footer=footer(base,bp);base_sha=sha(base)
 for label,target in cases.items():
  b,p=produce(target,stats);ftr=footer(b,p);same_footer=sha(ftr)==sha(base_footer);same_source=sha(b)==base_sha;same_size=len(b)==len(base);reused=same_footer and same_size
  if reused:meta=bm;charge=0
  else:meta,charge=guarded_metadata(b,p)
  assert meta.equals(p.metadata)
  sel=(0,4,8,16);names=[meta.schema.column(c).path for c in sel];ranges=[]
  for c in sel:
   z=meta.row_group(0).column(c);a=min(v for v in(z.dictionary_page_offset,z.data_page_offset) if v is not None and v>=0);ranges.append((a,a+z.total_compressed_size))
  guard=Source(len(b),pieces=pieces(b,ranges));t=pq.ParquetFile(guard,metadata=meta,pre_buffer=False,buffer_size=0).read_row_group(0,columns=names,use_threads=False)
  assert t.equals(target.select(names).slice(0,128))
  report.append(dict(stats=stats,case=label,pair=pair,same_source=same_source,same_size=same_size,same_footer=same_footer,metadata_equal=meta.equals(bm),reused=reused,metadata_charge=charge,base_charge=base_charge,footer_bytes=len(ftr),physical=len(b),selected_bytes=sum(y-x for x,y in union(ranges)),selected_value_sha=canonical(t),source_sha=sha(b),footer_sha=sha(ftr)))
assert any(x['case']=='swap' and x['reused'] and not x['same_source'] for x in report)
assert any(x['case']=='rename-same-length' and not x['reused'] and x['same_size'] for x in report)
print(json.dumps(report,sort_keys=True,separators=(',',':')))
