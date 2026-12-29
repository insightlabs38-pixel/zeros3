"""Deterministic actual Parquet generation fixtures for native root proofs."""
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
def footer(b,p):return b[len(b)-8-p.metadata.serialized_size:]
def guarded_metadata(b,p):
 f=len(b)-8-p.metadata.serialized_size
 actual=Source(len(b),raw=b);m=pq.ParquetFile(actual,pre_buffer=False,buffer_size=0).metadata
 g=Source(len(b),pieces=pieces(b,actual.trace));result=pq.ParquetFile(g,pre_buffer=False,buffer_size=0).metadata
 assert result.equals(m)
 return result,sum(y-x for x,y in union(actual.trace))
expected=json.load(open(sys.argv[2]));dest=pathlib.Path(sys.argv[3]);dest.mkdir(parents=True,exist_ok=True);report=[]
for x in expected:
 stats=x['stats'];label=x['case'];target=cases[label]
 b,p=produce(target,stats);assert sha(b)==x['source_sha'] and sha(footer(b,p))==x['footer_sha']
 file=dest/f"stats-{int(stats)}-{label}.parquet";file.write_bytes(b)
 metadata_trace=Source(len(b),raw=b);meta=pq.ParquetFile(metadata_trace,pre_buffer=False,buffer_size=0).metadata
 footer_ranges=pieces(b,metadata_trace.trace)
 sel=(0,4,8,16);names=[meta.schema.column(c).path for c in sel];ranges=[]
 for c in sel:
  z=meta.row_group(0).column(c);a=min(v for v in(z.dictionary_page_offset,z.data_page_offset) if v is not None and v>=0);ranges.append((a,a+z.total_compressed_size))
 selected=pieces(b,ranges)
 def packed(data):return [dict(offset=a,length=z-a,sha=sha(v)) for a,z,v in data]
 report.append(dict(file=file.name,sha=sha(b),size=len(b),case=label,stats=stats,footer_sha=x['footer_sha'],value_sha=x['selected_value_sha'],names=names,footer_ranges=packed(footer_ranges),selected_ranges=packed(selected),expected_reuse=x['reused']))
print(json.dumps(report,sort_keys=True,separators=(',',':')))
