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
cache={};report=[]
for i,c in enumerate(receipt):
 def load(kind,ranges):
  out=[]
  for j,r in enumerate(ranges):
   b=(directory/f'{i}-{kind}-{j}.bin').read_bytes()
   assert len(b)==r['length'] and sha(b)==r['sha']
   out.append((r['offset'],r['offset']+r['length'],b))
  return out
 f=load(0,c['footer_ranges']);src=Source(c['size'],pieces=f)
 src.seek(c['size']-8);end=src.read(8);assert end[4:]==b'PAR1'
 size=struct.unpack('<I',end[:4])[0];src.seek(c['size']-8-size);foot=src.read(size+8);digest=sha(foot);assert digest==c['footer_sha']
 key=(c['size'],digest)
 reused=key in cache
 if not reused:cache[key]=pq.ParquetFile(Source(c['size'],pieces=f),pre_buffer=False,buffer_size=0).metadata
 assert reused==(c['case']=='swap')
 metadata=cache[key]
 data=Source(c['size'],pieces=load(1,c['selected_ranges']))
 result=pq.ParquetFile(data,metadata=metadata,pre_buffer=False,buffer_size=0).read_row_group(0,columns=c['names'],use_threads=False)
 v=canonical(result);assert v==c['value_sha']
 report.append(dict(file=c['file'],case=c['case'],stats=c['stats'],source_sha=c['sha'],footer_sha=digest,reused=reused,value_sha=v,selected_reads=sum(b-a for a,b in data.trace)))
print(json.dumps(report,sort_keys=True,separators=(',',':')))
