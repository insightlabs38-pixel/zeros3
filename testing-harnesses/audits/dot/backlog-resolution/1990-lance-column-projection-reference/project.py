import pathlib,struct,json,sys,hashlib,tempfile
import pyarrow as pa
from lance.file import LanceFileReader
sys.path.insert(0,'/tmp/zs-resume/studies/1975')
from closure import varint,wire,one
base=pathlib.Path('/tmp/zs-resume/studies/1980');d=pathlib.Path(__file__).parent
rows=json.loads((base/'data/manifest.json').read_text())
def vi(x):
 b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return bytes(b)
def lf(f,b):return vi((f<<3)|2)+vi(len(b))+b
def fields(b):
 out=[];i=0
 while i<len(b):
  start=i;k,i=varint(b,i);f,w=k>>3,k&7
  if w==0:v,i=varint(b,i)
  elif w==2:
   n,i=varint(b,i);assert n<=len(b)-i;v=b[i:i+n];i+=n
  elif w in (1,5):n=8 if w==1 else 4;assert n<=len(b)-i;v=b[i:i+n];i+=n
  else:raise ValueError('unsupported protobuf')
  out.append((f,w,v,b[start:i]))
 return out
def packed(fs,k):
 vals=[]
 for f,w,v,raw in fs:
  if f!=k:continue
  if w==0:vals.append(v)
  elif w==2:
   i=0
   while i<len(v):x,i=varint(v,i);vals.append(x)
  else:raise ValueError('invalid packed field')
 return vals
def simple_encoding(raw):
 x=wire(raw);assert set(x) in ({2},{3}),x.keys()
def align(buf):
 n=(-len(buf))%64
 if n:buf.extend(b'\0'*n)
def project(body,names):
 a,c,g,ng,nc,maj,minor,magic=struct.unpack('<QQQIIHH4s',body[-40:])
 assert magic==b'LANC' and (maj,minor) in ((0,3),(2,1),(2,2)) and ng==1 and a<=c<=g
 o,n=struct.unpack_from('<QQ',body,g);descriptor=body[o:o+n];desc=fields(descriptor)
 schema=next(v for f,w,v,r in desc if f==1);sc=fields(schema);assert all(f==1 for f,w,v,r in sc)
 fs=[v for f,w,v,r in sc if f==1];assert len(fs)==nc
 by={}
 for i,f in enumerate(fs):
  m=wire(f);name=one(m,2).decode();typ=one(m,5).decode();assert one(m,4,0)==(1<<64)-1 and not m.get(10)
  assert typ in ('int64','int32','binary','fixed_size_list:float:8')
  if name in by:raise ValueError('duplicate field')
  by[name]=(i,f)
 assert len(set(names))==len(names)
 buf=bytearray();mapping={};ranges=[];cols=[]
 def transfer(o,n):
  assert o<=a and n<=a-o
  key=(o,n)
  if key not in mapping:
   align(buf);at=len(buf);buf.extend(body[o:o+n]);mapping[key]=at;ranges.append(dict(source=o,destination=at,bytes=n,sha256=hashlib.sha256(body[o:o+n]).hexdigest()))
  return mapping[key]
 def remap(raw,of,sf,page):
  fs=fields(raw);offsets=packed(fs,of);sizes=packed(fs,sf);assert len(offsets)==len(sizes)
  new=[transfer(o,n)for o,n in zip(offsets,sizes)]
  out=bytearray()
  if new:out.extend(lf(of,b''.join(vi(x)for x in new)))
  for f,w,v,r in fs:
   if f==of:continue
   if page and f==4:simple_encoding(v)
   if not page and f==1:simple_encoding(v)
   if not page and f==2:out.extend(lf(2,remap(v,1,2,True)))
   else:out.extend(r)
  return bytes(out)
 for name in names:
  i,f=by[name];o,n=struct.unpack_from('<QQ',body,c+i*16);assert a<=o<=c and n<=c-o
  cols.append(remap(body[o:o+n],3,4,False))
 align(buf);global_pos=len(buf);new_schema=b''.join(lf(1,by[name][1])for name in names)
 descriptor=b''.join(lf(1,new_schema)if f==1 else r for f,w,v,r in desc);buf.extend(descriptor);gn=len(descriptor)
 meta_start=len(buf);cm=[]
 for v in cols:cm.append((len(buf),len(v)));buf.extend(v)
 cmo=len(buf)
 for o,n in cm:buf.extend(struct.pack('<QQ',o,n))
 gbo=len(buf);buf.extend(struct.pack('<QQ',global_pos,gn));buf.extend(struct.pack('<QQQIIHH4s',meta_start,cmo,gbo,1,len(cols),maj,minor,b'LANC'))
 return bytes(buf),ranges
results=[]
for r in rows:
 p=base/'data'/(r['name']+'.lance');body=p.read_bytes();source=LanceFileReader(str(p)).read_all().to_table()
 for names in [['id','size'],['size','id'],['line'],['vec','line']]:
  blob,ranges=project(body,names)
  with tempfile.NamedTemporaryFile(suffix='.lance') as tmp:
   tmp.write(blob);tmp.flush();rd=LanceFileReader(tmp.name);got=rd.read_all().to_table()
   assert got.equals(source.select(names)),(r['name'],names,got.schema,source.select(names).schema)
   assert rd.read_range(101,73).to_table().equals(source.select(names).slice(101,73))
  results.append(dict(name=r['name'],columns=names,rows=len(source),original=len(body),projected=len(blob),source_payload=sum(x['bytes']for x in ranges),rewritten_overhead=len(blob)-sum(x['bytes']for x in ranges),sha256=hashlib.sha256(blob).hexdigest(),ranges=ranges))
  print(r['name'],','.join(names),len(body),len(blob),len(ranges),flush=True)
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
