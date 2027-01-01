import hashlib,io,json,pathlib,resource,sys,time
import pyarrow as pa,pyarrow.compute as pc,pyarrow.parquet as pq
root=pathlib.Path(sys.argv[1]);profile=sys.argv[2];mode=sys.argv[3];p=root/(profile+'.parquet')
class Meter(io.BufferedReader):
 def __init__(self,p):
  super().__init__(io.FileIO(p,'r'));self.count=0
 def read(self,size=-1):
  b=super().read(size);self.count+=len(b);return b
 def readinto(self,b):
  n=super().readinto(b);self.count+=n;return n
paths=json.loads((root/'paths.json').read_text());out={};prev=None;counts=0;start=time.monotonic()
if mode=='whole':
 raw=p.read_bytes();f=pa.BufferReader(raw);meter=None
else:meter=Meter(p);f=meter
q=pq.ParquetFile(f)
for batch in q.iter_batches(batch_size=65536,columns=['file_path'] if mode!='pos' else ['file_path','pos'],use_threads=False):
 c=batch.column(0)
 if c.null_count:raise ValueError('null path')
 rr=pc.run_end_encode(c);last=0
 for end,key in zip(rr.run_ends.to_pylist(),rr.values.to_pylist()):
  if prev is not None and key<prev:raise ValueError('order')
  n=end-last
  if mode=='pos':
   vals=batch.column(1).slice(last,n).to_numpy(zero_copy_only=False)
   import numpy as np
   prior=out.get(key,0)
   if not np.array_equal(vals,np.arange(prior,prior+n,dtype=np.int64)):raise ValueError('position')
  prev=key;out[key]=out.get(key,0)+n;counts+=n;last=end
assert out==paths and counts==q.metadata.num_rows
h=hashlib.sha256()
for key,n in out.items():
 b=key.encode();h.update(len(b).to_bytes(4,'little')+b+n.to_bytes(8,'little'))
print(json.dumps(dict(profile=profile,mode=mode,rows=counts,paths=len(out),path_run_sha=h.hexdigest(),source_bytes=p.stat().st_size,read_bytes=p.stat().st_size if mode=='whole' else meter.count,rss_kib=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss,wall_ms=round((time.monotonic()-start)*1000,3),groups=q.metadata.num_row_groups),sort_keys=True))
