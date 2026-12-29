"""Actual Arrow selected row-group semantic replay on byte-range-only reader."""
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
report=[]
for f in pins:
 path=pathlib.Path(f['path']);raw=path.read_bytes();assert sha(raw)==f['sha'] and len(raw)==f['size']
 stock=pq.ParquetFile(path);m=stock.metadata;cols=m.num_columns
 footer=len(raw)-8-m.serialized_size;assert raw[-4:]==b'PAR1' and struct.unpack('<I',raw[-8:-4])[0]==m.serialized_size
 for g in (0,m.num_row_groups//4,m.num_row_groups//2,3*m.num_row_groups//4,m.num_row_groups-1):
  for cs in ((0,cols//4,cols//2,cols-1),tuple(sorted(random.Random(g+3794).sample(range(cols),min(8,cols))))):
   names=[m.schema.column(c).path for c in cs]
   expected=stock.read_row_group(g,columns=names,use_threads=False)
   digest=canonical(expected)
   q=Source(len(raw),raw=raw);r=pq.ParquetFile(q,pre_buffer=False,buffer_size=0)
   actual=r.read_row_group(g,columns=names,use_threads=False)
   assert canonical(actual)==digest
   planned=[(0,4),(footer,len(raw))]
   for c in cs:
    z=m.row_group(g).column(c);a=min(v for v in(z.dictionary_page_offset,z.data_page_offset) if v is not None and v>=0);planned.append((a,a+z.total_compressed_size))
   # The ideal metadata + chunks may not match Arrow's actual footer read-ahead.
   ideal=pieces(raw,planned)
   bad=Source(len(raw),pieces=ideal)
   try:
    rb=pq.ParquetFile(bad,pre_buffer=False,buffer_size=0)
    v=rb.read_row_group(g,columns=names,use_threads=False)
    assert canonical(v)==digest
    ideal_ok=True
   except OSError:ideal_ok=False
   charged=pieces(raw,q.trace)
   # The recipient cannot fall back to original file; reads only independent, range-digest-tagged bytes.
   for a,b,data in charged:assert sha(data)==sha(raw[a:b])
   guarded=Source(len(raw),pieces=charged)
   rr=pq.ParquetFile(guarded,pre_buffer=False,buffer_size=0)
   out=rr.read_row_group(g,columns=names,use_threads=False)
   assert canonical(out)==digest and guarded.trace==q.trace
   report.append(dict(file=f['name'],size=len(raw),group=g,cols=len(cs),rows=out.num_rows,value_ipc_sha=digest,ideal_ok=ideal_ok,ideal_union_bytes=sum(b-a for a,b,_ in ideal),actual_requested_bytes=sum(b-a for a,b in q.trace),actual_union_bytes=sum(b-a for a,b,_ in charged),ranges=[dict(offset=a,length=b-a,sha=sha(v)) for a,b,v in charged],reads=[dict(offset=a,length=b-a) for a,b in q.trace]))
print(json.dumps(report,sort_keys=True,separators=(',',':')))
