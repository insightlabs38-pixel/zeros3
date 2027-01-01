import pathlib,hashlib,struct,json,sys,collections,random
S=struct.Struct('>i40sQ')
def sha(x):return hashlib.sha256(x).digest()
def item(p):b=p.read_bytes();return sha(b)+struct.pack('>Q',len(b))
def inv(r):
 out=set();n=0;size=0
 for p in sorted((pathlib.Path(r)/'src').rglob('*')):
  if p.is_symlink() or not p.is_file():continue
  x=item(p);out.add(x);n+=1;size+=int.from_bytes(x[32:],'big')
 return out,n,size
def commitment(a):return sha(b''.join(sorted(a)))
def checksum(x):return int.from_bytes(sha(b'IBLT-check\0'+x)[:8],'big')
def indexes(x,m):
 assert m>=3
 h=sha(b'IBLT-index\0'+x)
 out=[]
 for k in range(3):
  i=int.from_bytes(h[8*k:8*k+8],'big')%m
  while i in out:i=(i+1)%m
  out.append(i)
 return out
def add(cs,x,sgn):
 n=int.from_bytes(x,'big');h=checksum(x)
 for i in indexes(x,len(cs)):
  c=cs[i];c[0]+=sgn;c[1]^=n;c[2]^=h
def sketch(a,m):
 cs=[[0,0,0] for _ in range(m)]
 for x in a:add(cs,x,1)
 return b''.join(S.pack(c,x.to_bytes(40,'big'),h) for c,x,h in cs)
def decode(a,payload,expected_count,expected_commit):
 if len(payload)%S.size:return None
 m=len(payload)//S.size
 if m<3:return None
 cs=[[c,int.from_bytes(x,'big'),h] for c,x,h in S.iter_unpack(payload)]
 for x in a:add(cs,x,-1)
 plus=set();minus=set()
 def pure(i):
  c,x,h=cs[i]
  if abs(c)!=1:return None
  b=x.to_bytes(40,'big')
  if checksum(b)!=h or i not in indexes(b,m):return None
  return c,b
 q=collections.deque(i for i in range(m) if pure(i))
 while q:
  i=q.popleft();p=pure(i)
  if p is None:continue
  s,x=p
  if x in plus or x in minus:return None
  (plus if s>0 else minus).add(x)
  add(cs,x,-s)
  q.extend(indexes(x,m))
 if any(any(c) for c in cs) or not minus<=a or plus&a:return None
 got=(a-minus)|plus
 if len(got)!=expected_count or commitment(got)!=expected_commit:return None
 return got
def prefix(a,b):
 # Receiver announces 16, 256 or 4096-bit-prefix group count+digest.
 # Sender requests only differing groups. Actual framed byte arithmetic
 # includes bidirectional prefix IDs/counts, not a transport implementation.
 def groups(x,bits):
  d=collections.defaultdict(list)
  for v in x:d[int.from_bytes(v[:2],'big')>>(16-bits)].append(v)
  return {k:sorted(v) for k,v in d.items()}
 best=[]
 for bits in (4,8,12):
  A,B=groups(a,bits),groups(b,bits);out=set();bytes_=40;changed=0
  # Fixed complete table avoids ambiguous omissions.
  bytes_+=(1<<bits)*36
  for k in range(1<<bits):
   x,y=A.get(k,[]),B.get(k,[])
   if len(x)==len(y) and sha(b''.join(x))==sha(b''.join(y)):out.update(x)
   else:
    changed+=1;bytes_+=2+4+40*len(y);out.update(y)
  assert out==b and commitment(out)==commitment(b)
  best.append(dict(bits=bits,bytes=bytes_,changed=changed))
 return best
def report(label,a,b):
 full=40*len(b)+40;expected=commitment(b);total=40;attempts=[];result=None
 for m in (32,128,512,2048,8192,32768):
  if total+S.size*m+8>=full:break
  p=sketch(b,m);total+=len(p)+8;got=decode(a,p,len(b),expected)
  attempts.append(dict(cells=m,bytes=len(p),pass_exact=got is not None))
  if got is not None:
   assert got==b;result=got;break
 if result is None:total+=full
 # Corrupted checksum/expectation cannot authorize omission.
 if attempts:
  p=bytearray(sketch(b,attempts[-1]['cells']));p[0]^=1
  assert decode(a,p,len(b),expected) is None
  assert decode(a,sketch(b,attempts[-1]['cells']),len(b),bytes(32)) is None
 print(json.dumps(dict(case=label,sender=len(a),receiver=len(b),symmetric_diff=len(a^b),common=len(a&b),sender_digest=commitment(a).hex(),receiver_digest=expected.hex(),full=full,iblt_retry_total=total,iblt_exact=result is not None,attempts=attempts,prefix=prefix(a,b)),sort_keys=True))
A,an,asize=inv(sys.argv[1]);B,bn,bsize=inv(sys.argv[2])
print(json.dumps(dict(actual_go_source_files=[an,bn],actual_source_bytes=[asize,bsize],unique=[len(A),len(B)],exact_set_intersection=len(A&B),source_digest=[commitment(A).hex(),commitment(B).hex()])))
report('actual_1.27.0_to_1.27.5',A,B);report('actual_reverse',B,A);report('identical',A,A)
rng=random.Random(5179);aa=sorted(A);bb=sorted(B-A);rng.shuffle(aa);rng.shuffle(bb)
for n in (4,16,64,256,1024):
 sel=set(aa[n:])|set(bb[:min(n,len(bb))]);report('real_tuple_replace_'+str(n),A,sel)
report('half',A,set(aa[::2]));report('empty',A,set())
