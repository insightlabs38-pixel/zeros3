"""Generic versioned sparse page Merkle: arbitrary element-width phase and scalar/empty controls."""
import bisect,hashlib,json,math,struct,pathlib,time
import numpy as np,zarr
d=pathlib.Path(__file__).parent
P=65536
H=lambda b:hashlib.sha256(b).digest()
leaf=lambda b:H(b'Z3SM1L'+b)
branch=lambda a,b:H(b'Z3SM1B'+a+b)
def hdr(shape,dt,n):
 v=json.dumps([list(shape),dt.str,n,P],separators=(',',':')).encode();return b'Z3SM1R'+struct.pack('<I',len(v))+v
class Sparse:
 def __init__(self,shape,dt,fill,pages):
  self.dt=np.dtype(dt).newbyteorder('<');self.w=self.dt.itemsize;self.n=math.prod(shape)*self.w;self.count=(self.n+P-1)//P;self.level=(self.count-1).bit_length() if self.count else 0
  self.header=hdr(shape,self.dt,self.n);u=np.asarray(fill,dtype=self.dt).tobytes();assert len(u)==self.w;self.fill=u*((P+self.w-1)//self.w+1)
  self.pages={i:bytes(b) for i,b in pages.items() if bytes(b)!=self.default(i)};self.keys=sorted(self.pages)
  self.empty=[H(b'Z3SM1E')];self.memo={};self.full={};self.visits=0
  for j in range(self.level):self.empty.append(branch(self.empty[-1],self.empty[-1]))
 def fullpage(self,phase):return self.fill[phase:phase+P]
 def default(self,i):
  n=max(0,min(P,self.n-i*P));phase=i*P%self.w;return self.fill[phase:phase+n]+bytes(P-n)
 def fullnode(self,l,phase):
  k=l,phase
  if k not in self.full:
   self.full[k]=leaf(self.fullpage(phase)) if l==0 else branch(self.fullnode(l-1,phase),self.fullnode(l-1,(phase+(1<<(l-1))*P)%self.w))
  return self.full[k]
 def node(self,l,i):
  k=l,i
  if k in self.memo:return self.memo[k]
  self.visits+=1;lo=i<<l;hi=(i+1)<<l
  if lo>=self.count:return self.empty[l]
  j=bisect.bisect_left(self.keys,lo)
  if hi<=self.n//P and (j==len(self.keys) or self.keys[j]>=hi):return self.fullnode(l,lo*P%self.w)
  x=leaf(self.pages.get(i,self.default(i))) if l==0 else branch(self.node(l-1,i*2),self.node(l-1,i*2+1))
  self.memo[k]=x;return x
 def root(self):return H(self.header+self.node(self.level,0))
 def proof(self,i):return [self.node(l,(i>>l)^1) for l in range(self.level)]
 def prove(self,i,b,p):
  x=leaf(b)
  for l,a in enumerate(p):x=branch(a,x) if i>>l&1 else branch(x,a)
  return H(self.header+x)==self.root()
def dense(shape,dt,b):
 leaves=[leaf(b[i:i+P].ljust(P,b'\0')) for i in range(0,len(b),P)]
 n=1<<(len(leaves)-1).bit_length() if leaves else 1;leaves.extend([H(b'Z3SM1E')]*(n-len(leaves)))
 while len(leaves)>1:leaves=[branch(leaves[i],leaves[i+1]) for i in range(0,len(leaves),2)]
 return H(hdr(shape,dt,len(b))+leaves[0])
def moderate(name,a):
 dt=np.dtype(a.dtype).newbyteorder('<');raw=np.ascontiguousarray(a[...],dtype=dt).tobytes();shape=tuple(a.shape);fill=a.fill_value
 if fill is None:raise ValueError('undefined fill')
 pages={i//P:raw[i:i+P].ljust(P,b'\0') for i in range(0,len(raw),P)};tr=Sparse(shape,dt,fill,pages)
 assert tr.root()==dense(shape,dt,raw)
 for i in tr.keys:
  q=pages[i];pr=tr.proof(i);assert tr.prove(i,q,pr) and not tr.prove(i,bytes([q[0]^1])+q[1:],pr)
 return dict(case=name,shape=shape,dtype=dt.str,logical=len(raw),pages=tr.count,changed=len(tr.pages),phase_period=dt.itemsize//math.gcd(dt.itemsize,P),root=tr.root().hex(),sha256=hashlib.sha256(raw).hexdigest())
results=[]
base=pathlib.Path('/tmp/zs-resume/studies/2110/v2')
for p in sorted(base.iterdir()):
 if not p.is_dir():continue
 try:
  a=zarr.open_array(str(p),mode='r');row=moderate(p.name,a);results.append(row);print(json.dumps(row),flush=True)
 except Exception as e:print('unsupported external fixture',p.name,repr(e),flush=True)
# Genuine source bytes grouped into raw 3/5/7-byte elements. Irregular native-grid
# producer layouts are separate; external Zarr actual dtype support may vary.
source=pathlib.Path('/tmp/zs-base223/zeros3.go').read_bytes()
for w in [3,5,7,12]:
 dt=np.dtype(f'V{w}');shape=(1003,79);n=math.prod(shape)*w;fill=np.void(bytes(range(1,w+1)))
 values=np.full(shape,fill,dtype=dt);values[10:14,11:15]=np.frombuffer(source[:16*w],dtype=dt).reshape(4,4);values[-3:,-2:]=np.frombuffer(source[16*w:22*w],dtype=dt).reshape(3,2)
 p=d/f'raw-{w}';a=zarr.create_array(str(p),shape=shape,dtype=dt,chunks=(99,11),fill_value=fill,zarr_format=3);a[:]=values
 row=moderate(p.name,a);results.append(row);print(json.dumps(row),flush=True)
# Actual huge sparse raw3 producer, no full logical SHA or allocation.
w=3;dt=np.dtype('V3');shape=(1<<25,1024);fill=np.void(b'\x11\x22\x33');p=d/'huge-raw3'
a=zarr.create_array(str(p),shape=shape,dtype=dt,chunks=(8,128),fill_value=fill,zarr_format=3)
points=[(0,0),(12345,371),((1<<25)-4,1000)]
for i,(x,y) in enumerate(points):a[x:x+4,y:y+4]=np.frombuffer(source[i*48:(i+1)*48],dtype=dt).reshape(4,4)
tr0=Sparse(shape,dt,fill,{});pages={};decoded=0;physical=0
def put(off,b):
 while b:
  i,pos=divmod(off,P);take=min(len(b),P-pos)
  if i not in pages:pages[i]=bytearray(tr0.default(i))
  pages[i][pos:pos+take]=b[:take];off+=take;b=b[take:]
for q in p.rglob('*'):
 if not q.is_file() or q.name=='zarr.json':continue
 coords=tuple(map(int,str(q.relative_to(p)).split('/')[1:]));lo=[c*k for c,k in zip(coords,a.chunks)];hi=[min(x+k,s) for x,k,s in zip(lo,a.chunks,shape)]
 b=np.ascontiguousarray(a[tuple(slice(x,y) for x,y in zip(lo,hi))],dtype=dt);decoded+=b.nbytes;physical+=1
 for i,row in enumerate(b):put(((lo[0]+i)*shape[1]+lo[1])*w,row.tobytes())
tr=Sparse(shape,dt,fill,pages);actual=tr.root();want={}
for j,(x,y) in enumerate(points):
 b=np.frombuffer(source[j*48:(j+1)*48],dtype=dt).reshape(4,4)
 for (i,k),v in np.ndenumerate(b):
  off=((x+i)*shape[1]+y+k)*w;i0,pos=divmod(off,P)
  # The point value may cross the page boundary.
  rem=v.tobytes()
  while rem:
   i0,pos=divmod(off,P);take=min(P-pos,len(rem))
   if i0 not in want:want[i0]=bytearray(tr0.default(i0))
   want[i0][pos:pos+take]=rem[:take];rem=rem[take:];off+=take
oracle=Sparse(shape,dt,fill,want);assert actual==oracle.root() and tr.pages==oracle.pages
# Independently compare default phase cycling against dense raw fill across 27 pages.
for w in [3,5,7,12]:
 u=bytes(range(1,w+1));dt2=np.dtype(f'V{w}');shape2=((27*P)//w+1,);v=np.void(u);b=u*shape2[0];q=Sparse(shape2,dt2,v,{});assert q.root()==dense(shape2,dt2,b)
row=dict(case='huge-raw3',shape=shape,dtype=dt.str,logical=tr.n,decoded=decoded,cells=physical,pages=tr.count,changed=len(tr.pages),phase_period=w//math.gcd(w,P),default_nodes=len(tr.full),sparse_visits=tr.visits,root=actual.hex())
results.append(row);print(json.dumps(row),flush=True)
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
