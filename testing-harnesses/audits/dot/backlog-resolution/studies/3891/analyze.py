"""Actual logical fixed-row query vs Parquet writer geometry."""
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
import tempfile
report=[]
for f in (pins[0],pins[2]):
 raw=pathlib.Path(f['path']).read_bytes();assert sha(raw)==f['sha']
 original=pq.ParquetFile(pa.BufferReader(raw)).read()
 cols=original.num_columns;N=original.num_rows;assert N==2048
 dictionary=[f'token{c:03d}' for c in range(0,cols,2)]
 queries=[(row,tuple(cols0)) for row in (0,512,1024,1536,2032) for cols0 in ((0,cols//4,cols//2,cols-1),tuple(sorted(random.Random(row+3891).sample(range(cols),8))))]
 for rg in (16,64,256,1024,2048):
  for stats in (True,False):
   sink=pa.BufferOutputStream()
   pq.write_table(original,sink,row_group_size=rg,use_dictionary=dictionary,compression='snappy',write_statistics=stats,data_page_version='2.0',version='2.6')
   b=sink.getvalue().to_pybytes();pf=pq.ParquetFile(pa.BufferReader(b));m=pf.metadata
   assert original.equals(pf.read())
   if rg==16 and stats:assert b==raw
   foot=len(b)-8-m.serialized_size
   ideal=pieces(b,[(0,4),(foot,len(b))])
   try:
    pq.ParquetFile(Source(len(b),pieces=ideal),pre_buffer=False,buffer_size=0).metadata
    ideal_ok=True
   except OSError:ideal_ok=False
   metadata_trace=Source(len(b),raw=b)
   pm=pq.ParquetFile(metadata_trace,pre_buffer=False,buffer_size=0).metadata
   footer_ranges=pieces(b,metadata_trace.trace)
   guarded_meta=Source(len(b),pieces=footer_ranges)
   metadata=pq.ParquetFile(guarded_meta,pre_buffer=False,buffer_size=0).metadata
   assert metadata.equals(pm) and guarded_meta.trace==metadata_trace.trace
   total_selected=total_actual=total_cold=0;values=[]
   for row,cs in queries:
    g=row//rg;start=row%rg
    names=[f'token{c:03d}' for c in cs]
    want=original.select(names).slice(row,16)
    selected=[]
    for c in cs:
     z=m.row_group(g).column(c);a=min(v for v in(z.dictionary_page_offset,z.data_page_offset) if v is not None and v>=0);selected.append((a,a+z.total_compressed_size))
    got=Source(len(b),pieces=pieces(b,selected))
    t=pq.ParquetFile(got,metadata=metadata,pre_buffer=False,buffer_size=0).read_row_group(g,columns=names,use_threads=False).slice(start,16)
    assert t.equals(want)
    cold=Source(len(b),raw=b);tc=pq.ParquetFile(cold,pre_buffer=False,buffer_size=0).read_row_group(g,columns=names,use_threads=False).slice(start,16);assert tc.equals(want)
    total_selected+=sum(y-x for x,y in union(selected));total_actual+=sum(y-x for x,y in got.trace);total_cold+=sum(y-x for x,y in union(cold.trace))
    values.append(canonical(t))
   report.append(dict(file=f['name'],cols=cols,rows=N,rg=rg,stats=stats,physical=len(b),footer=m.serialized_size,ideal_metadata_ok=ideal_ok,actual_metadata_union=sum(y-x for x,y,_ in footer_ranges),raw_data=len(b)-m.serialized_size-8,source_sha=sha(b),query_count=len(queries),query_value_sha=sha(''.join(values).encode()),selected_union=total_selected,actual_selected=total_actual,cold_individual_union=total_cold,reuse_footer_once=total_selected+sum(y-x for x,y,_ in footer_ranges)))
print(json.dumps(report,sort_keys=True,separators=(',',':')))
