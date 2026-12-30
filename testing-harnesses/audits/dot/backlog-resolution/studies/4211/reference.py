import bisect,collections,hashlib,json,pathlib,random,sys,zlib
p=pathlib.Path(sys.argv[1]);manifest=json.loads(pathlib.Path('studies/4204/out/fixture-manifest.json').read_text());raw=(p/'pages.bin').read_bytes()
def sha(b):return hashlib.sha256(b).hexdigest()
def u(n):
 b=bytearray()
 while n>=128:b.append(n&127|128);n>>=7
 b.append(n);return bytes(b)
def readu(b,o):
 v=0
 for i in range(10):
  x=b[o];o+=1;v|=(x&127)<<(7*i)
  if x<128:return v,o
 raise ValueError('varint')
def lcp(a,b):
 for i,(x,y) in enumerate(zip(a,b)):
  if x!=y:return i
 return min(len(a),len(b))
def parse(b,count):
 out=[];o=0
 for _ in range(count):
  k,o=readu(b,o);key=b[o:o+k];o+=k;n,o=readu(b,o);posts=[]
  for j in range(n):v,o=readu(b,o);posts.append(v)
  out.append((key,posts))
 assert o==len(b);return out
def code(items,rear):
 out=bytearray();prev=b''
 for k,posts in items:
  c=lcp(prev,k);s=k[c:];out+=u(len(prev)-c if rear else c)+u(len(s))+s+u(len(posts));a=0
  for v in posts:out+=u(v-a);a=v
  prev=k
 return bytes(out)
def decode(b,count,rear):
 o=0;prev=b'';a=[]
 for i in range(count):
  c,o=readu(b,o);n,o=readu(b,o);c=len(prev)-c if rear else c
  assert 0<=c<=len(prev);k=prev[:c]+b[o:o+n];o+=n;n,o=readu(b,o);posts=[];v=0
  for j in range(n):w,o=readu(b,o);v+=w;posts.append(v)
  a.append((k,posts));prev=k
 assert o==len(b);return a
def dirwire(keys):
 return b''.join(u(len(k))+k for k in keys)
def separators(last,first):
 assert last<first
 c=lcp(last,first);s=first[:c+1];assert last<s<=first
 return s
coh=collections.defaultdict(list)
for m in manifest:
 b=raw[m['offset']:m['offset']+m['size']];assert sha(b)==m['contentSHA'];coh[m['file']].append((m,parse(b,m['keys'])))
out=[]
for name,ps in coh.items():
 first=[a[0][0] for _,a in ps];last=[a[-1][0] for _,a in ps];sep=[separators(a,b) for a,b in zip(last,first[1:])]
 assert all(a<b for a,b in zip(sep,sep[1:]))
 bits={'bounds':dirwire([x for p in zip(first,last) for x in p]),'first_only':dirwire(first+[last[-1]]),'short_separator':dirwire([first[0]]+sep+[last[-1]])}
 rows={k:v for _,a in ps for k,v in a};keys=sorted(rows);assert len(rows)==sum(m['keys'] for m,_ in ps)
 front=rear=frontz=rearz=0
 for m,a in ps:
  f=code(a,False);r=code(a,True);assert decode(f,len(a),False)==decode(r,len(a),True)==a
  front+=len(f);rear+=len(r);frontz+=len(zlib.compress(f,3));rearz+=len(zlib.compress(r,3))
 rng=random.Random(4211);queries=[]
 for _ in range(128):queries.append(('positive',keys[rng.randrange(len(keys))]))
 for _ in range(128):queries.append(('near-key',keys[rng.randrange(len(keys))]+b'\0'))
 for a,b in zip(last,first[1:]):
  v=a+b'\0'
  if v<b:queries.append(('gap',v))
 queries.extend([('outside',b''),('outside',last[-1]+b'\xff')])
 groups={}
 for mode in ['bounds','first_only','short_separator']:
  count=collections.Counter();reads=collections.Counter();wire=collections.Counter()
  for shape,k in queries:
   i=-1
   if first[0]<=k<=last[-1]:
    if mode=='bounds':
     j=bisect.bisect_left(last,k)
     if j<len(first) and first[j]<=k:i=j
    elif mode=='first_only':i=bisect.bisect_right(first,k)-1
    else:i=bisect.bisect_right(sep,k)
   got=None
   if i>=0:
    m,a=ps[i];assert sha(raw[m['offset']:m['offset']+m['size']])==m['contentSHA']
    j=bisect.bisect_left(a,(k,[]))
    if j<len(a) and a[j][0]==k:got=a[j][1]
    reads[shape]+=1;wire[shape]+=m['size']
   assert got==rows.get(k),(name,mode,shape,k)
   count[shape]+=1
  groups[mode]={'queries':dict(count),'pageReads':dict(reads),'canonicalDecodedBytes':dict(wire),'keyDirectoryRawBytes':len(bits[mode]),'keyDirectoryZlibBytes':len(zlib.compress(bits[mode],3))}
 out.append({'name':name,'keys':len(rows),'pages':len(ps),'frontRaw':front,'rearRaw':rear,'frontZlib':frontz,'rearZlib':rearz,'routing':groups})
print(json.dumps(out,separators=(',',':')))
