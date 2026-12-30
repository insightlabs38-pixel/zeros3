import pathlib,sys,json,gzip,hashlib,random,collections,re,pyarrow as pa
src=pathlib.Path('studies/4202/model.py').read_text();exec(src[src.index('def zz('):src.index('res=[]')])
def sha(b):return hashlib.sha256(b).hexdigest()
base_src=pathlib.Path('studies/4198/model.py').read_text();exec(base_src[base_src.index('def u('):base_src.index('results=[];tokens={')])
def split(key):
 a=re.split(b'([0-9]+)',key)
 literals=tuple(a[::2]);digits=a[1::2]
 if any(len(x)>19 for x in digits):return (key,),[]
 return literals,digits
def encode(items):
 names={};templates=[];body=bytearray();pv={};prior=0
 for k,ords in items:
  l,nums=split(k)
  if l not in names:names[l]=len(templates);templates.append(l)
  idx=names[l];body+=u(idx);old=pv.setdefault(idx,[0]*len(nums))
  for i,n in enumerate(nums):
   x=int(n);body+=u(len(n))+u(zz(x-old[i]));old[i]=x
  body+=u(len(ords))+u(zz(ords[0]-prior));prior=ords[0];last=prior
  for x in ords[1:]:body+=u(x-last);last=x
 header=bytearray(u(len(templates)))
 for t in templates:
  header+=u(len(t))
  for l in t:header+=u(len(l))+l
 return bytes(header+body)
def decode(b):
 at=0;n,at=readu(b,at);templates=[]
 for _ in range(n):
  k,at=readu(b,at);t=[]
  for _ in range(k):z,at=readu(b,at);t.append(b[at:at+z]);at+=z
  templates.append(t)
 out={};pv={};prior=0
 while at<len(b):
  idx,at=readu(b,at);t=templates[idx];old=pv.setdefault(idx,[0]*(len(t)-1));k=bytearray(t[0])
  for i in range(len(t)-1):
   width,at=readu(b,at);v,at=readu(b,at);x=old[i]+unzz(v);assert x>=0;old[i]=x;d=str(x).encode().zfill(width);assert len(d)==width;k+=d+t[i+1]
  n,at=readu(b,at);a,at=readu(b,at);o=prior+unzz(a);assert o>=0;prior=o;ords=[o]
  for _ in range(n-1):v,at=readu(b,at);o+=v;ords.append(o)
  out[bytes(k)]=ords
 return out
root=pathlib.Path(sys.argv[1]);long=pathlib.Path(sys.argv[2]);mf=json.loads(pathlib.Path('studies/4196/out/result.json').read_text());results=[]
for f in mf:
 d=long if f['name'].startswith(('chicken-','insect-')) else root;p=(d/f['name']).read_bytes();assert sha(p)==f['wireSHA'];raw=gzip.decompress(p) if f['name'].endswith('.gz') else p
 lines=raw.splitlines(keepends=True);i=0;ordinal=0;keys=collections.defaultdict(list)
 while i<len(lines):
  h=lines[i].rstrip(b'\r\n');i+=1;keys[h[1:]].append(ordinal);ordinal+=1;n=0
  while not lines[i].startswith(b'+'):n+=len(lines[i].rstrip(b'\r\n'));i+=1
  i+=1;m=0;ql=0
  while m<n or ql==0:m+=len(lines[i].rstrip(b'\r\n'));i+=1;ql+=1
  assert m==n
 assert ordinal==f['records'];pages=[];items=[];p=bytearray();last=b'';prior=0
 for k in sorted(keys):
  r=delta_row(k,keys[k],last,prior)
  if p and len(p)+len(r)>16384:pages.append((bytes(p),items));p=bytearray();items=[];last=b'';prior=0;r=delta_row(k,keys[k],last,prior)
  p+=r;items.append((k,keys[k]));last=k;prior=keys[k][0]
 if p:pages.append((bytes(p),items))
 front=template=adaptive=frRaw=tmRaw=chosen=0
 for p,items in pages:
  q=encode(items);assert decode(q)==delta_decode(p)==dict(items)
  a=z(p);b=z(q);front+=a;template+=b;adaptive+=min(a,b)+1;chosen+=b<a;frRaw+=len(p);tmRaw+=len(q)
 results.append(dict(file=f['name'],records=ordinal,pages=len(pages),frontRaw=frRaw,templateRaw=tmRaw,frontZstd=front,templateZstd=template,adaptiveZstd=adaptive,templateChosen=chosen))
print(json.dumps(results,indent=2))
