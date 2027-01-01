import hashlib, json, pathlib, struct, itertools, random
import numpy as np
import netCDF4 as nc
out=pathlib.Path(__file__).parent/'out'
types={1:'i1',2:'S1',3:'i2',4:'i4',5:'f4',6:'f8',7:'u1',8:'u2',9:'u4',10:'i8',11:'u8'}
def hashb(b):return hashlib.sha256(b).hexdigest()
def wire(x,typ):
 dt=np.dtype(types[typ]).newbyteorder('>')
 return np.asarray(x).astype(dt,copy=False).tobytes(order='C')
def pad(n):return (n+3)&~3
class Header:
 def __init__(self,path):
  self.f=path.open('rb');self.size=path.stat().st_size;self.padding_notes=[]
  magic=self.read(4);assert magic[:3]==b'CDF' and magic[3] in (1,2,5)
  self.version=magic[3];self.width=8 if self.version==5 else 4
  self.records=self.num();assert self.records!=(1<<(8*self.width))-1,'streaming count held'
  self.dims=self.list(10,lambda:(self.name(),self.num()))
  assert len({n for n,_ in self.dims})==len(self.dims)
  assert sum(d==0 for _,d in self.dims)<=1
  self.attrs=self.attributes()
  self.vars=self.list(11,self.var)
  assert len({v['name'] for v in self.vars})==len(self.vars)
  self.header=self.f.tell()
  records=[v for v in self.vars if v['record']]
  self.record_stride=sum(v['padded'] for v in records)
  if len(records)==1:self.record_stride=records[0]['raw']
  for v in self.vars:
   if v['record']:v['stride']=self.record_stride
   else:v['stride']=0
   v['shape']=[self.records if self.dims[i][1]==0 else self.dims[i][1] for i in v['ids']]
   v['dimensions']=[self.dims[i][0] for i in v['ids']]
   if not v['record'] or self.records:
    end=v['begin']+v['raw']+(self.records-1)*v['stride'] if v['record'] else v['begin']+v['raw']
    assert self.header<=v['begin']<=end<=self.size,(path,v,end,self.size)
  fixed=sorted((v['begin'],v['begin']+v['raw']) for v in self.vars if not v['record'])
  assert all(x[1]<=y[0] for x,y in zip(fixed,fixed[1:])),path
  if records:
   rr=sorted(records,key=lambda v:v['begin'])
   assert not fixed or fixed[-1][1]<=rr[0]['begin']
   assert all(x['begin']+x['padded']==y['begin'] for x,y in zip(rr,rr[1:])),(path,'record layout')
 def read(self,n):
  assert 0<=n<=self.size-self.f.tell()
  b=self.f.read(n);assert len(b)==n;return b
 def n(self,width):return int.from_bytes(self.read(width),'big')
 def num(self):return self.n(self.width)
 def name(self):
  n=self.num();pos=self.f.tell();b=self.read(pad(n))
  if any(b[n:]):self.padding_notes.append({'kind':'name','offset':pos+n,'bytes':b[n:].hex()})
  return b[:n].decode('utf8')
 def list(self,tag,fn):
  t=self.n(4);n=self.num()
  if t==0:assert n==0;return []
  assert t==tag and n<100000
  return [fn() for _ in range(n)]
 def attr(self):
  name=self.name();typ=self.n(4);n=self.num();assert typ in types and (typ<=6 or self.version==5)
  size=n*np.dtype(types[typ]).itemsize
  pos=self.f.tell();b=self.read(pad(size))
  if any(b[size:]):self.padding_notes.append({'kind':'attribute','offset':pos+size,'bytes':b[size:].hex()})
  return {'name':name,'type':typ,'count':n,'raw':b[:size].hex()}
 def attributes(self):return self.list(12,self.attr)
 def var(self):
  name=self.name();rank=self.num();assert rank<=1024
  ids=[self.num() for _ in range(rank)];assert all(i<len(self.dims) for i in ids)
  a=self.attributes();typ=self.n(4);assert typ in types and (typ<=6 or self.version==5)
  vsize=self.num();begin=self.n(4 if self.version==1 else 8)
  shape=[self.dims[i][1] for i in ids];record=bool(shape and shape[0]==0);assert all(d>0 for d in shape[record:])
  raw=int(np.prod(shape[record:],dtype=object))*np.dtype(types[typ]).itemsize
  padded=pad(raw);assert vsize==(padded if self.version==5 or padded<=0xfffffffc else 0xffffffff),(name,vsize,padded)
  return dict(name=name,ids=ids,type=typ,attrs=a,raw=raw,padded=padded,begin=begin,record=record)
 def point(self,v,point):
  shape=v['shape'];assert len(shape)==len(point) and all(0<=i<d for i,d in zip(point,shape))
  rec=v['record'];off=0
  for d,i in zip(shape[rec:],point[rec:]):off=off*d+i
  size=np.dtype(types[v['type']]).itemsize
  begin=v['begin']+off*size+(point[0]*v['stride'] if rec else 0)
  self.f.seek(begin)
  return self.read(size),begin
 def close(self):self.f.close()
def compare_attrs(parsed,actual):
 assert [a['name'] for a in parsed]==actual.ncattrs()
 for a in parsed:
  x=actual.getncattr(a['name'])
  raw=bytes.fromhex(a['raw'])
  if a['type']==2:
   # Python high-level API may discard trailing NUL in a text attribute.
   assert (x.encode('utf8') if isinstance(x,str) else bytes(x)).rstrip(b'\x00')==raw.rstrip(b'\x00')
  else:assert wire(x,a['type'])==raw,(a,x)
def verify(path):
 h=Header(path);rows=[];total=0
 with nc.Dataset(path) as d:
  d.set_auto_maskandscale(False);d.set_auto_chartostring(False)
  assert [x[0] for x in h.dims]==list(d.dimensions)
  assert [v['name'] for v in h.vars]==list(d.variables)
  compare_attrs(h.attrs,d)
  for name,n in h.dims:
   assert len(d.dimensions[name])==(h.records if n==0 else n)
   assert d.dimensions[name].isunlimited()==(n==0)
  for v in h.vars:
   a=d.variables[v['name']]
   assert list(a.shape)==v['shape'] and list(a.dimensions)==v['dimensions']
   compare_attrs(v['attrs'],a)
   n=int(np.prod(v['shape'],dtype=object));rng=random.Random(332+len(v['name']))
   if n:
    points=[tuple(0 for _ in a.shape),tuple(x-1 for x in a.shape)]
    points.extend(tuple(rng.randrange(x) for x in a.shape) for _ in range(30))
   else:points=[]
   queries=[]
   for point in points:
    given,off=h.point(v,point);expect=wire(a[point],v['type']);assert given==expect,(path,v['name'],point,given.hex(),expect.hex())
    queries.append({'point':point,'offset':off,'bytes':len(given),'sha256':hashb(given)})
   total+=len(queries)
   rows.append({'schema':v,'queries':queries})
 h.close()
 return {'file':path.name,'version':h.version,'header_bytes':h.header,'records':h.records,'record_stride':h.record_stride,'dimensions':h.dims,'attrs':h.attrs,'nonzero_header_padding':h.padding_notes,'variables':rows,'queries':total}
files=sorted(pathlib.Path('/tmp/zs-netcdf5292-originals').glob('*.nc'))+sorted(pathlib.Path('/tmp/zs-netcdf5292-produced').glob('*.nc'))
rows=[]
for p in files:
 r=verify(p);rows.append(r);print(p.name,r['version'],r['records'],r['record_stride'],r['queries'],'nonzero_padding',len(r['nonzero_header_padding']),flush=True)
(out/'oracle.json').write_text(json.dumps(rows,indent=2)+'\n')
print('actual_files',len(rows),'actual_queries',sum(r['queries'] for r in rows))
