"""Generic sorted paged catalog reference, no dense-coordinate assumptions."""
from pathlib import Path
import base64,bisect,collections,gzip,hashlib,io,json,random,struct,sys,time
sha=lambda b:hashlib.sha256(b).digest()
src=Path(sys.argv[1]);cat=json.loads((src/'catalog.json').read_bytes())['refs']
def u(x):
 assert x>=0
 b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return bytes(b)
def rec(b,p):
 v=0
 for shift in range(0,70,7):
  q=b[p];p+=1;v|=(q&127)<<shift
  if q<128:return v,p
 raise ValueError('integer')
def blob(b):return u(len(b))+b
def readblob(b,p):
 n,p=rec(b,p);assert p+n<=len(b);return b[p:p+n],p+n
def zz(n):return n*2 if n>=0 else -n*2-1
def unzz(n):return n//2 if n%2==0 else -(n//2)-1
def norm(v):
 if isinstance(v,list):
  if len(v)==1:return ('whole',v[0])
  return ('range',v[0],v[1],v[2])
 if isinstance(v,str):
  return ('inline',base64.b64decode(v[7:]) if v.startswith('base64:') else v.encode())
 return ('inline',json.dumps(v,ensure_ascii=False,separators=(',',':')).encode())
def encode(dataset,stride,compressed):
 rows=sorted((k.encode(),norm(v)) for k,v in dataset.items())
 labels=sorted({v[1] for _,v in rows if v[0]!='inline'});ids={s:i for i,s in enumerate(labels)}
 pages=[];fences=[]
 for n in range(0,len(rows),stride):
  p=bytearray();prev=b'';offsets={}
  for k,v in rows[n:n+stride]:
   pfx=0
   while pfx<min(len(k),len(prev)) and k[pfx]==prev[pfx]:pfx+=1
   p+=u(pfx)+blob(k[pfx:]);prev=k
   if v[0]=='inline':p+=b'\0'+blob(v[1])
   else:
    sid=ids[v[1]]
    if v[0]=='whole':p+=b'\1'+u(sid)
    else:
     off=v[2];p+=b'\2'+u(sid)+u(zz(off-offsets.get(sid,0)))+u(v[3]);offsets[sid]=off
  fences.append(rows[n][0]);pages.append(gzip.compress(p,mtime=0) if compressed else bytes(p))
 header=bytearray(b'GVR1')+bytes([compressed])+u(len(rows))+u(stride)+u(len(labels))
 for s in labels:header+=blob(s.encode())
 header+=u(len(pages));cursor=0
 for k,p in zip(fences,pages):header+=blob(k)+struct.pack('<QI32s',cursor,len(p),sha(p));cursor+=len(p)
 return bytes(header)+b''.join(pages)
def open_desc(b):
 assert b[:4]==b'GVR1';compressed=b[4];p=5
 count,p=rec(b,p);stride,p=rec(b,p);nl,p=rec(b,p);labels=[]
 for _ in range(nl):s,p=readblob(b,p);labels.append(s.decode())
 np,p=rec(b,p);assert np==(count+stride-1)//stride;pages=[];fences=[];end=0
 for _ in range(np):
  k,p=readblob(b,p);off,n,h=struct.unpack_from('<QI32s',b,p);p+=44
  assert off==end and n>0 and (not fences or fences[-1]<k)
  fences.append(k);pages.append((off,n,h));end+=n
 assert p+end==len(b)
 return compressed,count,stride,labels,p,pages,fences
def page(b,h,i):
 compressed,count,stride,labels,start,pages,fences=h
 off,n,digest=pages[i];p=b[start+off:start+off+n];assert sha(p)==digest
 if compressed:p=gzip.decompress(p)
 at=0;prev=b'';offsets={};out={}
 for _ in range(min(stride,count-i*stride)):
  prefix,at=rec(p,at);assert prefix<=len(prev);suffix,at=readblob(p,at);k=prev[:prefix]+suffix
  assert k>prev or not prev;prev=k;typ=p[at];at+=1
  if typ==0:v,at=readblob(p,at);v=('inline',v)
  else:
   sid,at=rec(p,at)
   if typ==1:v=('whole',labels[sid])
   else:
    assert typ==2;delta,at=rec(p,at);n,at=rec(p,at);off=offsets.get(sid,0)+unzz(delta);assert off>=0;offsets[sid]=off;v=('range',labels[sid],off,n)
  out[k]=v
 assert at==len(p) and next(iter(out))==fences[i];return out
r=random.Random(2815)
sparse={k:v for k,v in cat.items() if k.startswith('.') or r.random()<0.13}
mixed={('group/part-'+str(i%13)+'/x/'+k):v for i,(k,v) in enumerate(sparse.items())}
mixed.update({'metadata/whole':['aligned-0.h5'],'metadata/zero':['aligned-1.h5',0,0],'metadata/empty':'','metadata/binary':'base64:AAECCg==','metadata/unicode':'λ雪','a':'simple','a/b':'nested independently'})
for label,data in [('actual-dense',cat),('actual-sparse',sparse),('mixed-generic',mixed)]:
 oracle={k.encode():norm(v) for k,v in data.items()}
 queries=r.choices(list(oracle),k=1024)+[b'not-existing-key',b'\x00',b'zzzzzzzz']
 raw=json.dumps({'version':1,'refs':data},ensure_ascii=False,separators=(',',':')).encode()
 for stride in [32,64,128,256,512]:
  for compressed in [0,1]:
   start=time.perf_counter();b=encode(data,stride,compressed);encode_ms=(time.perf_counter()-start)*1000
   h=open_desc(b);actual={}
   for i in range(len(h[-2])):actual.update(page(b,h,i))
   assert actual==oracle
   physical=0;pages={};start=time.perf_counter()
   for q in queries:
    i=bisect.bisect_right(h[-1],q)-1
    if i<0:got=None
    else:
     if i not in pages:pages[i]=page(b,h,i);physical+=h[-2][i][1]
     got=pages[i].get(q)
    assert got==oracle.get(q)
   print(label,len(data),len(raw),len(gzip.compress(raw,mtime=0)),stride,compressed,len(b),len(gzip.compress(b,mtime=0)),h[-3],len(pages),physical,round(encode_ms,3),round((time.perf_counter()-start)*1000,3),sep='\t')
