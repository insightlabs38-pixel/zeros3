"""Actual independent verified immutable footer reuse for selected Arrow queries."""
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
prior=json.load(open(sys.argv[2]))
report=[]
for f in pins:
 path=pathlib.Path(f['path']);raw=path.read_bytes();assert sha(raw)==f['sha']
 m=pq.ParquetFile(path).metadata;footer=len(raw)-8-m.serialized_size;cols=m.num_columns
 # Independently decode the actual immutable footer from a source that does not
 # hold original raw bytes, then reuse only the resulting metadata object.
 meta_pieces=pieces(raw,[(0,4),(footer,len(raw))])
 meta_src=Source(len(raw),pieces=meta_pieces)
 pinned=pq.ParquetFile(meta_src,pre_buffer=False,buffer_size=0).metadata
 assert pinned.equals(m)
 rows=[]
 queries=[x for x in prior if x['file']==f['name']]
 for old in queries:
  g=old['group'];cs=(0,cols//4,cols//2,cols-1) if old['cols']==4 else tuple(sorted(random.Random(g+3794).sample(range(cols),min(8,cols))))
  names=[m.schema.column(c).path for c in cs]
  ranges=[]
  for c in cs:
   z=pinned.row_group(g).column(c)
   a=min(v for v in(z.dictionary_page_offset,z.data_page_offset) if v is not None and v>=0)
   ranges.append((a,a+z.total_compressed_size))
  selected=pieces(raw,ranges)
  guarded=Source(len(raw),pieces=selected)
  out=pq.ParquetFile(guarded,metadata=pinned,pre_buffer=False,buffer_size=0).read_row_group(g,columns=names,use_threads=False)
  assert canonical(out)==old['value_ipc_sha']
  # Check no metadata fallback, all requested physical intervals are selected.
  assert all(any(a<=lo<hi<=b for a,b,_ in selected) for lo,hi in guarded.trace)
  rows.append(dict(group=g,cols=len(cs),value_ipc_sha=old['value_ipc_sha'],bytes=sum(b-a for a,b,_ in selected),actual_requested=sum(b-a for a,b in guarded.trace),ranges=[dict(offset=a,length=b-a,sha=sha(v)) for a,b,v in selected]))
 report.append(dict(file=f['name'],size=len(raw),source_sha=f['sha'],footer_bytes=sum(b-a for a,b,_ in meta_pieces),footer_ranges=[dict(offset=a,length=b-a,sha=sha(v)) for a,b,v in meta_pieces],metadata_actual_requested=sum(b-a for a,b in meta_src.trace),prior_repeated_union=sum(x['actual_union_bytes'] for x in queries),queries=rows,reused_total=sum(x['bytes'] for x in rows)+sum(b-a for a,b,_ in meta_pieces)))
print(json.dumps(report,sort_keys=True,separators=(',',':')))
