"""Actual byte/request counters for source-backed VLEN and promoted Arrow/Parquet ranges."""
import pathlib,sys,json,hashlib,struct,io,math
import pyarrow as pa,pyarrow.ipc as ipc,pyarrow.parquet as pq
roots={4529:pathlib.Path(sys.argv[1]),4532:pathlib.Path(sys.argv[2])};out=pathlib.Path(sys.argv[3]);sha=lambda b:hashlib.sha256(b).hexdigest()
class Counter(io.RawIOBase):
 def __init__(self,path):self.f=open(path,'rb');self.calls=0;self.bytes=0
 def seekable(self):return True
 def readable(self):return True
 def tell(self):return self.f.tell()
 def seek(self,off,whence=0):return self.f.seek(off,whence)
 def read(self,n=-1):z=self.f.read(n);self.calls+=1;self.bytes+=len(z);return z
 def readinto(self,b):z=self.read(len(b));b[:len(z)]=z;return len(z)
 def close(self):
  if not self.closed:self.f.close()
  super().close()
 def reset(self):self.calls=self.bytes=0
rows=[]
for study,root in roots.items():
 refid=4530 if study==4529 else 4533
 refs=json.load(open(f'studies/{refid}/out/result.json'))['rows']
 for q,ref in zip(json.load(open(f'studies/{study}/out/result.json'))['rows'],refs):
  values=[];nil=[]
  for x,p in zip(q['values'],ref['records']):
   z=bytes.fromhex(x['hex']);values.append(list(struct.unpack(('<' if q['endian']=='LE' else '>')+'H'*(len(z)//2),z)) if q['mode']=='numeric' else z.decode());nil.append(p['heap']==0)
  queries=[(0,len(values)),(0,min(10,len(values))),(max(0,len(values)-13),min(13,len(values)))]+[(a,min(1+j%31,len(values)-a)) for j in range(29) for a in [(j*29+j*j*7)%len(values)]]
  native=[];f=Counter(root/q['file']);assert sha(pathlib.Path(root/q['file']).read_bytes())==q['fileSHA']
  for off,n in queries:
   f.reset();z=[]
   for p in ref['records'][off:off+n]:
    if p['bytes']:f.seek(p['offset']);b=f.read(p['bytes']);assert sha(b)==p['sha']
    else:b=b''
    z.append(list(struct.unpack(('<' if q['endian']=='LE' else '>')+'H'*(len(b)//2),b)) if q['mode']=='numeric' else b.decode())
   assert z==values[off:off+n];native.append(dict(calls=f.calls,bytes=f.bytes))
  f.close();modes={}
  for mode in ('none','zstd'):
   for typ in ('arrow','parquet'):
    fmt=f'{typ}-{mode}';p=out/(f'{study}-{q["file"]}-{mode if typ=="arrow" or mode!="none" else "NONE"}.{typ}')
    f=Counter(p);a=pa.PythonFile(f,mode='r');rd=ipc.open_file(a) if typ=='arrow' else pq.ParquetFile(a);setup=dict(calls=f.calls,bytes=f.bytes);obs=[]
    for off,n in queries:
     f.reset();first,last=off//128,(off+n-1)//128;ts=[]
     for i in range(first,last+1):
      rb=rd.get_batch(i) if typ=='arrow' else rd.read_row_group(i);ts.append(pa.Table.from_batches([rb]) if typ=='arrow' else rb)
     got=pa.concat_tables(ts).slice(off-first*128,n).to_pydict();assert got=={'value':values[off:off+n],'hdf_nil_descriptor':nil[off:off+n]};obs.append(dict(calls=f.calls,bytes=f.bytes))
    a.close();modes[fmt]=dict(setup=setup,queries=obs)
  rows.append(dict(study=study,file=q['file'],queries=queries,source=native,modes=modes))
print(json.dumps(dict(rows=rows,queryCount=sum(len(r['queries']) for r in rows)),separators=(',',':')))
