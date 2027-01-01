import json,hashlib,hmac,heapq,math,collections,pathlib,random,sys,struct
U=1<<64
def digest(x):return hashlib.sha256(x).digest()
def commit(a):return digest(b''.join(sorted(a)))
def check(k,x):return int.from_bytes(hmac.digest(k,b'check\0'+x,'sha256')[:8],'big')
def jump(k,x,i,c):
 # Gap survival is ((i+1)(i+2))/((j+1)(j+2)).
 # Uniform integer in [1,2^64] and exact integer inverse, no platform float.
 u=int.from_bytes(hmac.digest(k,b'map\0'+x+struct.pack('>Q',c),'sha256')[:8],'big')+1
 q=((i+1)*(i+2)*U+u-1)//u
 z=max(i+2,(math.isqrt(1+4*q)-1)//2)
 if z*(z+1)<q:z+=1
 j=z-1;assert j>i and (j+1)*(j+2)>=q
 return j
def maps(k,x,cap):
 j,c=0,0
 while j<cap:
  yield j; j=jump(k,x,j,c);c+=1
class Encoder:
 def __init__(self,k,a):
  self.k=k;self.h=[(0,x,0,int.from_bytes(x,'big'),check(k,x)) for x in a];heapq.heapify(self.h);self.i=0
 def next(self):
  n=v=h=0
  while self.h and self.h[0][0]==self.i:
   j,x,c,y,z=heapq.heappop(self.h);n+=1;v^=y;h^=z
   heapq.heappush(self.h,(jump(self.k,x,j,c),x,c+1,y,z))
  self.i+=1;return n,v,h
def uvarint(v):
 b=bytearray()
 while v>=128:b.append((v&127)|128);v>>=7
 b.append(v);return bytes(b)
def wire(cell,n,i):
 c,x,h=cell;expected=2*n//(i+2);v=c-expected;q=(v<<1) if v>=0 else ((-v<<1)-1)
 return uvarint(q)+x.to_bytes(40,'big')+h.to_bytes(8,'big')
def unwire(b,n,i):
 p=0;q=0
 for j,x in enumerate(b[:10]):
  q|=(x&127)<<(7*j);p+=1
  if x<128:break
 else:raise ValueError('varint')
 if p!=len(b)-48 or uvarint(q)!=b[:p]:raise ValueError('canonical symbol')
 v=(q>>1) if not q&1 else -((q>>1)+1)
 c=2*n//(i+2)+v
 if c<0 or c>n:raise ValueError('count')
 return c,int.from_bytes(b[p:p+40],'big'),int.from_bytes(b[p+40:],'big')
def reconcile(a,b,k,cap_fraction=.2):
 # Full wire model identical to 5179; direct header+commitment shortcut.
 full=40*len(b)+40;target=commit(b);header=40
 if len(a)==len(b) and commit(a)==target:return dict(exact=True,cells=0,wire=header,full=full)
 # Account for cap before each serialized cell. Byte-based fallback is bounded.
 budget=int(full*cap_fraction);cap=max(1,budget//49+1)
 eA,eB=Encoder(k,a),Encoder(k,b)
 cells=[];future={};plus=set();minus=set();nz=0;used=0
 def update(i,sgn,y,h):
  nonlocal nz
  v=cells[i];old=any(v);v[0]+=sgn;v[1]^=y;v[2]^=h;nz+=int(any(v))-int(old)
 def pure(i):
  c,x,h=cells[i]
  if abs(c)!=1:return None
  b=x.to_bytes(40,'big')
  if check(k,b)!=h:return None
  if i not in maps(k,b,i+1):return None
  return c,b
 for i in range(cap):
  w=wire(eB.next(),len(b),i)
  if used+len(w)>budget:break
  used+=len(w);c,x,h=unwire(w,len(b),i);p,y,z=eA.next()
  q=[c-p,x^y,h^z]
  if i in future:
   f=future.pop(i);q[0]+=f[0];q[1]^=f[1];q[2]^=f[2]
  cells.append(q);nz+=int(any(q));todo=collections.deque([i])
  invalid=False
  while todo:
   j=todo.popleft();p=pure(j)
   if p is None:continue
   sign,item=p
   if item in plus or item in minus:invalid=True;break
   (plus if sign>0 else minus).add(item)
   yy=int.from_bytes(item,'big');hh=check(k,item)
   for at in maps(k,item,cap):
    if at<=i:update(at,-sign,yy,hh);todo.append(at)
    else:
     f=future.setdefault(at,[0,0,0]);f[0]-=sign;f[1]^=yy;f[2]^=hh
  if invalid:break
  if nz==0:
   if minus<=a and not plus&a:
    got=(a-minus)|plus
    if len(got)==len(b) and commit(got)==target:
     assert got==b
     return dict(exact=True,cells=len(cells),wire=header+used,full=full)
   # Never treat a zero cell array as permission without exact receipt proof.
 return dict(exact=False,cells=len(cells),wire=full+header+used,full=full)
def load_file_proxy():
 prior=json.loads(pathlib.Path(sys.argv[3]).read_text().splitlines()[0])
 a=[]
 for p in sys.argv[1:3]:
  x=set()
  for f in sorted((pathlib.Path(p)/'src').rglob('*')):
   if f.is_symlink() or not f.is_file():continue
   b=f.read_bytes();x.add(digest(b)+struct.pack('>Q',len(b)))
  a.append(x)
 assert [commit(x).hex() for x in a]==prior['source_digest']
 return a
def run(a,b,label):
 results=[]
 for i in range(5):
  k=digest(b'ZeroS3 reference session'+struct.pack('>I',i));v=reconcile(a,b,k);results.append(v)
 assert all(not x['exact'] or x['wire']<=x['full']*1.2+40 for x in results)
 assert all(x['wire']<=x['full']*1.2+40 for x in results)
 print(json.dumps(dict(case=label,sender=len(a),receiver=len(b),diff=len(a^b),results=results),sort_keys=True),flush=True)
A,B=load_file_proxy();run(A,B,'actual_1270_1275');run(B,A,'actual_reverse');run(A,A,'identical')
aa=sorted(A);bb=sorted(B-A);rng=random.Random(5179);rng.shuffle(aa);rng.shuffle(bb)
for n in (4,16,64,256,1024):run(A,set(aa[n:])|set(bb[:min(n,len(bb))]),'replace_'+str(n))
run(A,set(aa[::2]),'half');run(A,set(),'empty')
# Deterministic mapping sanity against CDF threshold at small and large indices.
for i in (0,1,19,4096,1<<40):
 k=b'c'*32;x=b'x'*40
 for c in range(100):
  j=jump(k,x,i,c);u=int.from_bytes(hmac.digest(k,b'map\0'+x+struct.pack('>Q',c),'sha256')[:8],'big')+1
  assert j>i and (j+1)*(j+2)*u>=(i+1)*(i+2)*U
  if j>i+1:assert j*(j+1)*u<(i+1)*(i+2)*U
