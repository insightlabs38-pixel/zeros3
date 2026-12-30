import pathlib,sys,json,gzip,hashlib,random,bisect,collections,time
import pyarrow as pa
root=pathlib.Path(sys.argv[1]);long=pathlib.Path(sys.argv[2]);pageLimit=int(sys.argv[3]) if len(sys.argv)>3 else 4096;mf=json.loads(pathlib.Path('studies/4196/out/result.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
def u(n):
 p=bytearray()
 while n>=128:p.append(n&127|128);n>>=7
 p.append(n);return bytes(p)
def readu(b,at):
 v=0
 for k in range(10):
  q=b[at];at+=1;v|=(q&127)<<(7*k)
  if q<128:return v,at
 raise ValueError('varint')
def prefix(a,b):
 n=min(len(a),len(b));i=0
 while i<n and a[i]==b[i]:i+=1
 return i
def row(key,ords,last):
 n=prefix(key,last);suffix=key[n:];b=u(n)+u(len(suffix))+suffix+u(len(ords));prev=0
 for x in ords:b+=u(x-prev);prev=x
 return b
def page_decode(b):
 at=0;last=b'';out={}
 while at<len(b):
  n,at=readu(b,at);size,at=readu(b,at);key=last[:n]+b[at:at+size];at+=size;m,at=readu(b,at);ords=[];prev=0
  for _ in range(m):d,at=readu(b,at);prev+=d;ords.append(prev)
  out[key]=ords;last=key
 return out
def z(b):return len(pa.compress(b,'zstd')) if b else 0
results=[];tokens={}
for f in mf:
 source=long if f['name'].startswith(('chicken-','insect-')) else root
 p=(source/f['name']).read_bytes();assert sha(p)==f['wireSHA'];raw=gzip.decompress(p) if f['name'].endswith('.gz') else p;assert sha(raw)==f['rawSHA']
 lines=raw.splitlines(keepends=True);i=0;keys=collections.defaultdict(list);token=collections.Counter()
 ordinal=0
 while i<len(lines):
  head=lines[i].rstrip(b'\r\n');i+=1;assert head.startswith(b'@');key=head[1:];keys[key].append(ordinal);token[key.split(None,1)[0] if key else b'']+=1;ordinal+=1
  n=0
  while not lines[i].startswith(b'+'):n+=len(lines[i].rstrip(b'\r\n'));i+=1
  i+=1;m=0;qlines=0
  while m<n or qlines==0:m+=len(lines[i].rstrip(b'\r\n'));i+=1;qlines+=1
  assert m==n
 assert ordinal==f['records']
 tokens[f['name']]=token
 order=sorted(keys);plain=b''.join(u(len(k))+k+u(len(keys[k]))+b''.join(u(v) for v in keys[k]) for k in order)
 flat=b'';prev=b''
 parts=[];page=bytearray();first=[]
 for k in order:
  q=row(k,keys[k],prev)
  if page and len(page)+len(q)>pageLimit:
   parts.append(bytes(page));page=bytearray();prev=b'';q=row(k,keys[k],prev)
  if not page:first.append(k)
  page+=q;prev=k
 if page:parts.append(bytes(page))
 flat_parts=[];prev=b''
 for k in order:flat_parts.append(row(k,keys[k],prev));prev=k
 flat=b''.join(flat_parts)
 compressed=[pa.compress(p,'zstd').to_pybytes() for p in parts];directory=b''.join(u(len(k))+k+u(len(p))+u(len(c)) for k,p,c in zip(first,parts,compressed))
 rng=random.Random(4198);samples=[order[rng.randrange(len(order))] for i in range(128)]+[b'absent:'+str(i).encode() for i in range(32)]
 read=0
 for k in samples:
  i=bisect.bisect_right(first,k)-1
  if i<0:found=[]
  else:
   p=pa.decompress(compressed[i],len(parts[i]),'zstd').to_pybytes();read+=len(p);found=page_decode(p).get(k,[])
  assert found==keys.get(k,[])
 for p,c in zip(parts,compressed):assert pa.decompress(c,len(p),'zstd').to_pybytes()==p
 results.append(dict(file=f['name'],records=ordinal,distinctHeaders=len(keys),duplicateOccurrences=ordinal-len(keys),distinctFirstTokens=len(token),duplicateFirstTokens=ordinal-len(token),plain=len(plain),plainZstd=z(plain),frontFlat=len(flat),frontFlatZstd=z(flat),pages=len(parts),pageBytes=sum(len(p) for p in parts),pageZstd=sum(len(c) for c in compressed),dirZstd=z(directory),sampled=len(samples),decodedQueryBytes=read))
pairs=[]
names=list(tokens)
for a in names:
 if '_R1.' not in a:continue
 b=a.replace('_R1.','_R2.')
 if b not in tokens:continue
 p,q=tokens[a],tokens[b];intersection=set(p)&set(q)
 pairs.append(dict(a=a,b=b,firstTokenDistinctA=len(p),firstTokenDistinctB=len(q),intersection=len(intersection),oneToOne=sum(p[k]==1 and q[k]==1 for k in intersection)))
print(json.dumps(dict(files=results,pairs=pairs),indent=2))
