import pathlib,sys,json,gzip,hashlib,random,bisect,collections,pyarrow as pa
src=pathlib.Path('studies/4198/model.py').read_text();exec(src[src.index('def u('):src.index('results=[];tokens={')])
root=pathlib.Path(sys.argv[1]);long=pathlib.Path(sys.argv[2]);mf=json.loads(pathlib.Path('studies/4196/out/result.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
def zz(x):return x*2 if x>=0 else -2*x-1
def unzz(x):return x//2 if x%2==0 else -(x//2)-1
def delta_row(k,ords,last,prior):
 n=prefix(k,last);s=k[n:];b=u(n)+u(len(s))+s+u(len(ords))+u(zz(ords[0]-prior));q=ords[0]
 for o in ords[1:]:b+=u(o-q);q=o
 return b
def delta_decode(b):
 i=0;last=b'';prior=0;out={}
 while i<len(b):
  n,i=readu(b,i);size,i=readu(b,i);k=last[:n]+b[i:i+size];i+=size;m,i=readu(b,i);a,i=readu(b,i);o=prior+unzz(a);assert o>=0;prior=o;ords=[o]
  for _ in range(m-1):d,i=readu(b,i);o+=d;ords.append(o)
  out[k]=ords;last=k
 return out
res=[]
for f in mf:
 d=long if f['name'].startswith(('chicken-','insect-')) else root;p=(d/f['name']).read_bytes();assert sha(p)==f['wireSHA'];raw=gzip.decompress(p) if f['name'].endswith('.gz') else p
 lines=raw.splitlines(keepends=True);i=0;ord=0;keys=collections.defaultdict(list)
 while i<len(lines):
  h=lines[i].rstrip(b'\r\n');i+=1;keys[h[1:]].append(ord);ord+=1;n=0
  while not lines[i].startswith(b'+'):n+=len(lines[i].rstrip(b'\r\n'));i+=1
  i+=1;m=0;ql=0
  while m<n or ql==0:m+=len(lines[i].rstrip(b'\r\n'));i+=1;ql+=1
  assert m==n
 assert ord==f['records'];order=sorted(keys);rnd=random.Random(4202);queries=[order[rnd.randrange(len(order))] for _ in range(128)]
 for j in range(32):
  x=order[rnd.randrange(len(order))]+b' ~absent'+str(j).encode();assert x not in keys;queries.append(x)
 arms=[]
 for target in (4096,16384,65536,1<<60):
  for delta in (False,True):
   pages=[];first=[];page=bytearray();last=b'';prior=0
   for k in order:
    ords=keys[k];b=delta_row(k,ords,last,prior) if delta else row(k,ords,last)
    if page and len(page)+len(b)>target:
     pages.append(bytes(page));page=bytearray();last=b'';prior=0;b=delta_row(k,ords,last,prior) if delta else row(k,ords,last)
    if not page:first.append(k)
    page+=b;last=k;prior=ords[0]
   if page:pages.append(bytes(page))
   cs=[pa.compress(p,'zstd').to_pybytes() for p in pages];directory=b''.join(u(len(k))+k+u(len(p))+u(len(c)) for k,p,c in zip(first,pages,cs))
   # full exact sorted dictionary and sampled near-key queries.
   count=0
   for p,c in zip(pages,cs):
    a=pa.decompress(c,len(p),'zstd').to_pybytes()
    decoded=delta_decode(a) if delta else page_decode(a)
    for k,ords in decoded.items():assert ords==keys[k];count+=1
   assert count==len(keys)
   # avoid reparsing a multi-megabyte flat dictionary repeatedly; paged
   # controls carry the meaningful selected lookup comparison.
   demand=0
   if target!=1<<60:
    for k in queries:
     j=bisect.bisect_right(first,k)-1
     if j<0:found=[]
     else:
      p=pa.decompress(cs[j],len(pages[j]),'zstd').to_pybytes();demand+=len(p);found=(delta_decode(p) if delta else page_decode(p)).get(k,[])
     assert found==keys.get(k,[])
   arms.append(dict(target=target,delta=delta,pages=len(pages),encodedBytes=sum(map(len,pages)),compressed=sum(map(len,cs)),directory=z(directory),selectedDecodedBytes=demand))
 res.append(dict(file=f['name'],records=ord,arms=arms))
print(json.dumps(res,indent=2))
