import pathlib,json,gzip,hashlib,math,struct,collections,time,zstandard as zstd
out=pathlib.Path(__file__).parent/'out';base=out.parent.parent
raw=gzip.decompress((base/'5345/out/native-graphs.json.gz').read_bytes())
graphs=json.loads(raw);cell=json.loads((base/'5327/out/oracle.json').read_text())['ids']
def uv(n):
 b=bytearray()
 while n>=128:b.append((n&127)|128);n>>=7
 b.append(n);return bytes(b)
def du(b,at):
 x=0;s=0
 while True:
  y=b[at];at+=1;x|=(y&127)<<s
  if not y&128:return x,at
  s+=7
def zz(n):return 2*n if n>=0 else -2*n-1
def unzz(n):return n//2 if n%2==0 else -(n//2)-1
def packbits(a,width):
 v=0
 for i,x in enumerate(a):v|=x<<(width*i)
 return v.to_bytes((width*len(a)+7)//8,'little')
def unpackbits(b,n,w):
 v=int.from_bytes(b,'little');return [(v>>(w*i))&((1<<w)-1)for i in range(n)]
def rank(a):return sum(math.comb(x,i+1)for i,x in enumerate(a))
def unrank(r,k,n):
 vals=[];hi=n
 for j in range(k,0,-1):
  lo=j-1;end=hi-1
  while lo<end:
   m=(lo+end+1)//2
   if math.comb(m,j)<=r:lo=m
   else:end=m-1
  vals.append(lo);r-=math.comb(lo,j);hi=lo
 assert r==0
 return vals[::-1]
def rank_perm(a,canonical):
 left=list(canonical);r=0
 for x in a:
  i=left.index(x);r=r*len(left)+i;left.pop(i)
 return r
def unrank_perm(r,canonical):
 k=len(canonical);digits=[]
 for j in range(1,k+1):r,d=divmod(r,j);digits.append(d)
 assert r==0;left=list(canonical);result=[]
 for d in digits[::-1]:result.append(left.pop(d))
 return result
def arr_bytes(n):return (max(0,n-1).bit_length()+7)//8
def pack_rice(gaps,p):
 # LSB unary ones then zero, followed by p-bit remainder.
 v=0;at=0
 for x in gaps:
  q=x>>p;v|=((1<<q)-1)<<at;at+=q+1;v|=(x&((1<<p)-1))<<at;at+=p
 return v.to_bytes((at+7)//8,'little')
def unpack_rice(b,k,p):
 v=int.from_bytes(b,'little');at=0;out=[]
 for _ in range(k):
  q=0
  while (v>>at)&1:q+=1;at+=1
  at+=1;out.append((q<<p)|((v>>at)&((1<<p)-1)));at+=p
 return out
def encode(a,n,i,mode):
 k=len(a);b=uv(k)
 if mode=='fixed':return b+packbits(a,(n-1).bit_length())
 if mode=='rank':return b+rank(a).to_bytes(arr_bytes(math.comb(n,k)),'little')
 if mode=='delta':
  if k:b+=uv(zz(a[0]-i))+b''.join(uv(y-x-1)for x,y in zip(a,a[1:]))
  return b
 if mode=='rice':
  gaps=[a[0]]+[y-x-1 for x,y in zip(a,a[1:])]if a else []
  choices=[(sum((x>>p)+1+p for x in gaps),p)for p in range(12)];p=min(choices)[1]
  return b+bytes([p])+pack_rice(gaps,p)
 raise ValueError(mode)
def decode(b,n,i,mode):
 k,at=du(b,0)
 if mode=='fixed':return unpackbits(b[at:],k,(n-1).bit_length())
 if mode=='rank':return unrank(int.from_bytes(b[at:],'little'),k,n)
 if mode=='rice':
  vals=unpack_rice(b[at+1:],k,b[at]);out=[]
  for x in vals:out.append(x+(out[-1]+1 if out else 0))
  return out
 if not k:return []
 x,at=du(b,at);out=[i+unzz(x)]
 for _ in range(k-1):x,at=du(b,at);out.append(out[-1]+x+1)
 assert at==len(b);return out
z=zstd.ZstdCompressor(level=3);result=[]
for g in graphs:
 e={int(k):v for k,v in g['Edges'].items()};ids=sorted(e);n=len(ids)
 assert sum(map(len,e.values()))==g['Links'] and all(len(v)==len(set(v))for v in e.values())
 bfs=[];seen=set()
 for root in g['Entries']+ids:
  if root in seen:continue
  q=collections.deque([root]);seen.add(root)
  while q:
   x=q.popleft();bfs.append(x)
   for y in sorted(e[x]):
    if y not in seen:seen.add(y);q.append(y)
 orders={'id':ids,'degree':sorted(ids,key=lambda x:(-len(e[x]),x)),'cell':sorted(ids,key=lambda x:(cell[x],x)),'bfs':bfs}
 for nm,order in orders.items():
  pos={x:i for i,x in enumerate(order)};assert len(pos)==n
  kbytes=0;seq_rank=[]
  for i,x in enumerate(order):
   original=[pos[y]for y in e[x]];canon=sorted(original);p=rank_perm(original,canon);b=p.to_bytes(arr_bytes(math.factorial(len(canon))),'little')
   assert unrank_perm(int.from_bytes(b,'little'),canon)==original;seq_rank.append(b);kbytes+=len(b)
  for mode in ('fixed','delta','rank','rice'):
   start=time.perf_counter();body=[]
   for i,x in enumerate(order):
    original=[pos[y]for y in e[x]];a=sorted(original);b=encode(a,n,i,mode)
    assert decode(b,n,i,mode)==a
    body.append(b)
   encdec=time.perf_counter()-start
   # Directory charges per-row offsets; permutation mapping for non-ID order (original IDs retained separately).
   mapping=b''.join(struct.pack('<I',x)for x in order)if nm!='id'else b''
   for page in (64,256):
    directory=4*(n+1);data=sum(map(len,body))
    compress=sum(len(z.compress(b''.join(body[i:i+page])))for i in range(0,n,page))
    ordered=sum(len(z.compress(b''.join(body[j]+seq_rank[j]for j in range(i,min(n,i+page)))))for i in range(0,n,page))
    result.append(dict(name=g['Name'],n=n,edges=g['Links'],order=nm,mode=mode,page=page,body=data,directory=directory,map=len(mapping),order_receipt=kbytes,raw_total=data+directory+len(mapping),zstd_total=compress+directory+len(mapping),ordered_zstd_total=ordered+directory+len(mapping),codec_roundtrip_seconds=encdec))
 print(g['Name'],n,g['Links'],'exact',flush=True)
(out/'sets.json').write_text(json.dumps({'source_sha':hashlib.sha256(raw).hexdigest(),'arms':result},indent=2)+'\n')
