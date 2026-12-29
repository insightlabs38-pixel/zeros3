"""Actual Arrow selected row-group semantic replay on byte-range-only reader."""
import hashlib,io,json,pathlib,sys,random,struct
import pyarrow as pa, pyarrow.parquet as pq
receipt=json.load(open(sys.argv[1])); directory=pathlib.Path(sys.argv[2])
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
for fi,f in enumerate(receipt):
 def load(qi,ranges):
  got=[]
  for ri,r in enumerate(ranges):
   b=(directory/f'{fi}-{qi}-{ri}.bin').read_bytes()
   assert len(b)==r['length'] and sha(b)==r['sha']
   got.append((r['offset'],r['offset']+r['length'],b))
  return got
 metadata=pq.ParquetFile(Source(f['size'],pieces=load(0,f['footer_ranges'])),pre_buffer=False,buffer_size=0).metadata
 cols=metadata.num_columns
 for qi,q in enumerate(f['queries'],1):
  g=q['group'];cs=(0,cols//4,cols//2,cols-1) if q['cols']==4 else tuple(sorted(random.Random(g+3794).sample(range(cols),min(8,cols))))
  names=[metadata.schema.column(c).path for c in cs]
  source=Source(f['size'],pieces=load(qi,q['ranges']))
  t=pq.ParquetFile(source,metadata=metadata,pre_buffer=False,buffer_size=0).read_row_group(g,columns=names,use_threads=False)
  digest=canonical(t);assert digest==q['value_ipc_sha']
  report.append(dict(file=f['file'],group=g,cols=len(cs),sha=digest,rows=t.num_rows,actual_read=sum(b-a for a,b in source.trace)))
assert len(report)==50
print(json.dumps(report,sort_keys=True,separators=(',',':')))
