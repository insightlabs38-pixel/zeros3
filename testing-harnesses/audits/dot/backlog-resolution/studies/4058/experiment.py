import pathlib,sys,json,hashlib,struct,collections,contextlib,io,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('sources4051',base/'4051/witness.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);cpp=x.cpp;j=cpp.j

def vi(n):return j.m.vi(n) if hasattr(j.m,'vi')else varint(n)
def varint(n):
 out=bytearray()
 while n>=128:out.append((n&127)|128);n>>=7
 out.append(n);return bytes(out)
def uv(b,p):return j.m.varint(b,p)
def take(b,p,n):assert n>=0 and p+n<=len(b);return b[p:p+n],p+n

def ext(n):
 out=bytearray()
 while n>=255:out.append(255);n-=255
 out.append(n);return bytes(out)

def seq_recipe(raw,plain):
 p=q=0;recipe=bytearray();count=0
 while p<len(raw):
  tok=raw[p];p+=1;lit=tok>>4
  if lit==15:
   while True:
    n=raw[p];p+=1;lit+=n
    if n!=255:break
  literal,p=take(raw,p,lit);assert literal==plain[q:q+lit];q+=lit;match=0;off=tok&15
  if p<len(raw):
   off=int.from_bytes(raw[p:p+2],'little');p+=2;assert 0<off<=q;match=(tok&15)+4
   if tok&15==15:
    while True:
     n=raw[p];p+=1;match+=n
     if n!=255:break
   assert q+match<=len(plain) and plain[q:q+match]==plain[q-off:q-off+match];q+=match
  recipe.extend(varint(lit));recipe.extend(varint(match));recipe.extend(varint(off));count+=1
 assert q==len(plain);return varint(count)+bytes(recipe)

def replay_recipe(recipe,plain):
 p=q=0;n,p=uv(recipe,p);out=bytearray()
 for i in range(n):
  lit,p=uv(recipe,p);match,p=uv(recipe,p);off,p=uv(recipe,p);assert q+lit+match<=len(plain)
  low=min(match-4,15)if match else off;assert 0<=low<=15;out.append(min(lit,15)<<4|low)
  if lit>=15:out.extend(ext(lit-15))
  out.extend(plain[q:q+lit]);q+=lit
  if match:
   assert i<n-1 and 0<off<=q and off<=65535 and match>=4;out.extend(off.to_bytes(2,'little'))
   if match>=19:out.extend(ext(match-19))
   q+=match
  else:assert i==n-1
 assert p==len(recipe)and q==len(plain);return bytes(out)

def parse_blocks(raw,block):
 p=0;out=[];value=bytearray()
 while p<len(raw):
  h=int.from_bytes(raw[p:p+3],'little');p+=3;n=h>>1;assert n>0 and p+n<=len(raw);body=raw[p:p+n];p+=n
  if h&1:plain=body;recipe=b''
  else:plain,_,_=cpp.decode(h.to_bytes(3,'little')+body,4,block);recipe=seq_recipe(body,plain);assert replay_recipe(recipe,plain)==body
  out.append((bool(h&1),len(plain),recipe));value.extend(plain)
 return bytes(value),out

def encode_stream(col,offset,blocks):
 out=bytearray(varint(col)+varint(offset)+varint(len(blocks)))
 for original,n,recipe in blocks:out.extend(bytes([int(original)])+varint(n)+varint(len(recipe))+recipe)
 return bytes(out)

def decode_stream(desc,columns):
 col,p=uv(desc,0);offset,p=uv(desc,p);n,p=uv(desc,p);value=columns[col];out=bytearray()
 for _ in range(n):
  original=desc[p];p+=1;ln,p=uv(desc,p);rn,p=uv(desc,p);rec,p=take(desc,p,rn);plain,offset=take(value,offset,ln);body=plain if original else replay_recipe(rec,plain);assert len(body)>0;out.extend((len(body)*2+original).to_bytes(3,'little'));out.extend(body)
 assert p==len(desc);return bytes(out)

def chunk_cost(blobs,size):
 d={}
 for blob in blobs:
  for p in range(0,len(blob),size):piece=blob[p:p+size];d.setdefault(hashlib.sha256(piece).digest(),len(piece))
 return sum(d.values()),len(d)

def main(root,jar):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.main(root,pathlib.Path(jar),True,True)
 receipt=json.loads(buf.getvalue());assert receipt==json.load(open(base/'4051/out/witness-full.json'));columns={};source_raw=[];opaque=[];recipes=[];result=[]
 for expected in sorted(receipt['files'],key=lambda f:f['file']):
  path=root/expected['file'];b=path.read_bytes();assert j.m.sha(b)==expected['sha'] and len(b)==expected['bytes'];source_raw.append(b);info=j.inspect(path);ranges=[];current=collections.defaultdict(bytearray);counters=collections.Counter()
  for st in info['stripes']:
   for k,col,off,n,*_ in st['streams']:
    if k!=1 or col==0 or n==0:continue
    plain,blocks=parse_blocks(b[off:off+n],info['compressionBlock']);start=len(current[col]);current[col].extend(plain);desc=encode_stream(col,start,blocks);ranges.append((off,n,desc));counters['rawData']+=n;counters['plain']+=len(plain);counters['blocks']+=len(blocks);counters['recipeBytes']+=len(desc);counters['compressedBlocks']+=sum(not o for o,_,_ in blocks)
  for c,v in current.items():
   if c in columns:assert columns[c]==v,(path.name,c)
   else:columns[c]=bytes(v)
  out=bytearray();p=0;manifest=bytearray(varint(len(ranges)));record=[]
  for off,n,desc in sorted(ranges):
   assert off>=p;gap=b[p:off];opaque.append(gap);recipes.append(desc);manifest.extend(varint(len(gap))+varint(len(desc)));out.extend(gap);stream=decode_stream(desc,columns);assert stream==b[off:off+n];out.extend(stream);p=off+n;record.append((len(gap),len(desc)))
  gap=b[p:];opaque.append(gap);out.extend(gap);manifest.extend(varint(len(gap)));recipes.append(bytes(manifest));assert bytes(out)==b
  result.append({'file':path.name,'bytes':len(b),'sha':j.m.sha(b),'opaqueBytes':len(b)-counters['rawData'],'manifestBytes':len(manifest),**counters})
 normalData=sum(len(v)for v in columns.values());rawTotal=sum(map(len,source_raw));overhead=sum(map(len,opaque))+sum(map(len,recipes));arms=[]
 for size in (4096,16384,65536):
  raw,rawN=chunk_cost(source_raw,size);gap,gapN=chunk_cost(opaque,size);rec,recN=chunk_cost(recipes,size);norm,normN=chunk_cost(columns.values(),size)
  arms.append({'chunkBytes':size,'rawFixedCASPayload':raw,'rawChunks':rawN,'normalizedFixedPayload':gap+rec+norm,'normalizedChunks':gapN+recN+normN,'opaquePayload':gap,'recipePayload':rec,'sharedDataPayload':norm})
 print(json.dumps({'files':result,'rawTotal':rawTotal,'normalizedUniqueColumns':len(columns),'normalizedUniqueDataBytes':normalData,'opaqueAndRecipeWithoutDedup':overhead,'normalizedNoOpaqueDedup':normalData+overhead,'arms':arms,'note':'exact source-only block reconstruction; fixed-cut modeled CAS payload, not native CDC or allocated-byte claim'},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
