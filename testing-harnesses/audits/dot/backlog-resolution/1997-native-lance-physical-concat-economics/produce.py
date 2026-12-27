import pathlib,struct,json,sys,hashlib,tempfile,itertools,base64
import pyarrow as pa
from lance.file import LanceFileReader
d=pathlib.Path(__file__).parent
sys.path.insert(0,'/tmp/zs-resume/studies/1975')
from closure import varint,wire,one
src=(pathlib.Path('/tmp/zs-resume/studies/1990/project.py').read_text())
exec(src[src.index('def vi('):src.index('def project(')])
def parse(body):
 a,c,g,ng,nc,maj,minor,magic=struct.unpack('<QQQIIHH4s',body[-40:])
 assert magic==b'LANC' and (maj,minor) in ((0,3),(2,1),(2,2)) and ng==1 and a<=c<=g
 o,n=struct.unpack_from('<QQ',body,g);desc=fields(body[o:o+n]);schema=next(v for f,w,v,r in desc if f==1);rows=one(wire(body[o:o+n]),2,0)
 assert rows>0
 cols=[]
 for i in range(nc):
  o,n=struct.unpack_from('<QQ',body,c+i*16);assert a<=o<=c and n<=c-o
  fs=fields(body[o:o+n]);raw=b''.join(r for f,w,v,r in fs if f!=2);cl=wire(raw)
  assert set(cl)=={1};enc=wire(one(cl,1));assert set(enc)=={2}
  typ=wire(one(wire(one(enc,2)),1));assert one(typ,1)==b'/lance.encodings.ColumnEncoding' and one(typ,2)==b'\x0a\x00'
  pages=[];pos=0
  for f,w,v,r in fs:
   if f!=2:continue
   p=wire(v);n=one(p,3,0);pri=one(p,5,0);assert n>0 and (pri==pos if (maj,minor)!=(0,3) else pri==0)
   pages.append((pos,n,v));pos+=n
  assert pos==rows;cols.append((raw,pages))
 return (maj,minor),a,desc,schema,rows,cols
def concat(bodies):
 geos=[parse(b)for b in bodies];vers,_,desc,schema,_,cols=geos[0]
 assert all(g[0]==vers and g[3]==schema and len(g[5])==len(cols)for g in geos), 'schema/version mismatch'
 assert all(b''.join(r for f,w,v,r in g[2] if f!=2)==b''.join(r for f,w,v,r in desc if f!=2)for g in geos)
 out=bytearray();maps={};ranges=[];cm=[]
 def transfer(src,o,n):
  a=geos[src][1];assert o<=a and n<=a-o
  key=(src,o,n)
  if key not in maps:align(out);maps[key]=len(out);out.extend(bodies[src][o:o+n]);ranges.append((src,o,n,maps[key]))
  return maps[key]
 colsout=[]
 for i,(raw,_) in enumerate(cols):
  col=bytearray(raw);left=0
  for j,g in enumerate(geos):
   r,pages=g[5][i];assert r==raw
   for pos,n,p in pages:
    fs=fields(p);offsets=packed(fs,1);sizes=packed(fs,2);assert len(offsets)==len(sizes)
    q=bytearray();new=[transfer(j,o,n)for o,n in zip(offsets,sizes)]
    if new:q.extend(lf(1,b''.join(vi(x)for x in new)))
    for f,w,v,r in fs:
     if f in (1,5):continue
     if f==4:simple_encoding(v)
     q.extend(r)
    if vers!=(0,3) and pos+left:q.extend(vi(5<<3)+vi(pos+left))
    col.extend(lf(2,q))
   left+=g[4]
  colsout.append(bytes(col))
 align(out);global_pos=len(out);total=sum(x[4]for x in geos);descriptor=b''.join(vi(2<<3)+vi(total)if f==2 else r for f,w,v,r in desc);out.extend(descriptor)
 meta=len(out)
 for b in colsout:cm.append((len(out),len(b)));out.extend(b)
 cmo=len(out)
 for o,n in cm:out.extend(struct.pack('<QQ',o,n))
 gbo=len(out);out.extend(struct.pack('<QQ',global_pos,len(descriptor)));out.extend(struct.pack('<QQQIIHH4s',meta,cmo,gbo,1,len(cols),*vers,b'LANC'))
 return bytes(out),ranges
results=[];controls=[];recipes=[]
for family in (1980,1989):
 base=pathlib.Path('/tmp/zs-resume/studies')/str(family)/'data';rr=json.loads((base/'manifest.json').read_text());groups={}
 for r in rr:
  p=base/(r['name']+'.lance');body=p.read_bytes();assert hashlib.sha256(body).hexdigest()==r['sha256'];g=parse(body)
  groups.setdefault((g[0],g[3]),[]).append((r,p,body,g))
 for z in groups.values():
  pairs=list(zip(z,z[1:]))
  if len(z)>2:pairs.append((z[-1],z[0]))
  for l,r in pairs:
   b,ranges=concat([l[2],r[2]])
   a=LanceFileReader(str(l[1])).read_all().to_table();c=LanceFileReader(str(r[1])).read_all().to_table();expected=pa.concat_tables([a,c])
   with tempfile.NamedTemporaryFile(suffix='.lance') as tmp:
    tmp.write(b);tmp.flush();rd=LanceFileReader(tmp.name);assert rd.read_all().to_table().equals(expected);lo=len(a)-31;assert rd.read_range(lo,81).to_table().equals(expected.slice(lo,81))
   result=dict(family=family,left=l[0]['name'],right=r[0]['name'],left_rows=len(a),right_rows=len(c),original=len(l[2])+len(r[2]),target=len(b),source_payload=sum(x[2]for x in ranges),sha256=hashlib.sha256(b).hexdigest(),ranges=len(ranges));results.append(result);print(result,flush=True)
   plan=[];end=0
   for j,o,n,at in ranges:
    assert at>=end
    if at>end:plan.append(dict(literal=base64.b64encode(b[end:at]).decode()))
    if n:plan.append(dict(source=j,offset=o,length=n))
    end=at+n
   if end<len(b):plan.append(dict(literal=base64.b64encode(b[end:]).decode()))
   recipes.append(dict(**result,plan=plan))

 vv=list(groups.values())
 for i in range(min(len(vv)-1,3)):
  try:concat([vv[i][0][2],vv[i+1][0][2]])
  except AssertionError as e:controls.append(str(e))
  else:raise AssertionError('mismatch accepted')
assert results and controls
(d/'recipes.json').write_text(json.dumps(recipes,separators=(',',':'))+'\n')
(d/'results.json').write_text(json.dumps(dict(results=results,controls=controls),indent=2)+'\n')
