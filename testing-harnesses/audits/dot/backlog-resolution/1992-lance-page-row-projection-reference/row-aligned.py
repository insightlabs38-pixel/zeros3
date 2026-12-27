import pathlib,struct,json,sys,hashlib,tempfile
from lance.file import LanceFileReader
sys.path.insert(0,'/tmp/zs-resume/studies/1975')
from closure import varint,wire,one
d=pathlib.Path(__file__).parent;base=pathlib.Path('/tmp/zs-resume/studies/1980')
exec((d/'projection-core.py').read_text())
def schema_geometry(body):
 a,c,g,ng,nc,maj,minor,magic=struct.unpack('<QQQIIHH4s',body[-40:]);assert magic==b'LANC' and ng==1
 off,n=struct.unpack_from('<QQ',body,g);desc=fields(body[off:off+n]);schema=fields(next(v for f,w,v,r in desc if f==1));by={}
 for i,(_,_,raw,_)in enumerate(schema):
  x=wire(raw);name=one(x,2).decode();o,l=struct.unpack_from('<QQ',body,c+i*16);col=wire(body[o:o+l]);enc=wire(one(col,1));assert set(enc)=={2} and not col.get(3) and not col.get(4);v=wire(one(wire(one(enc,2)),1));assert one(v,1)==b"/lance.encodings.ColumnEncoding" and one(v,2)==b"\x0a\x00"
  pos=0;pages=[]
  for r in col[2]:
   q=wire(r);n=one(q,3,0);priority=one(q,5,0);assert n>0 and (priority==pos if (maj,minor)!=(0,3) else priority==0)
   pages.append((pos,pos+n,r));pos+=n
  assert pos==one(wire(body[off:off+n]) if False else wire(b''.join(x[3]for x in desc)),2)
  by[name]=(pages,i)
 return by,maj,minor
# Refactor the known independent full-column projection into whole-page range projection.
s=(d/'projection-core.py').read_text();a=s.index('def project(');s=s[a:]
s=s.replace('def project(body,names):','def project_rows(body,names,lo,hi):\n byrange,major,minor=schema_geometry(body)')
s=s.replace('for f,w,v,r in fs:\n   if f==of:continue','for f,w,v,r in fs:\n   if f==of:continue\n   if page and f==5:continue')
s=s.replace('if not page and f==2:out.extend(lf(2,remap(v,1,2,True)))','if not page and f==2:continue')
s=s.replace('cols.append(remap(body[o:o+n],3,4,False))','''raw=body[o:o+n];col=bytearray(remap(raw,3,4,False))
  pages=byrange[name][0];sel=[(x,y,z)for x,y,z in pages if lo<=x and y<=hi]
  assert sel and sel[0][0]==lo and sel[-1][1]==hi
  for x,y,z in sel:
   p=remap(z,1,2,True)
   if (major,minor)!=(0,3) and x!=lo:p+=vi(5<<3)+vi(x-lo)
   col.extend(lf(2,p))
  cols.append(bytes(col))''')
s=s.replace('descriptor=b\'\'.join(lf(1,new_schema)if f==1 else r for f,w,v,r in desc)','descriptor=b\'\'.join(lf(1,new_schema)if f==1 else vi(2<<3)+vi(hi-lo) if f==2 else r for f,w,v,r in desc)')
exec(s)
results=[]
for r in json.loads((base/'data/manifest.json').read_text()):
 p=base/'data'/(r['name']+'.lance');body=p.read_bytes();by,ma,mi=schema_geometry(body);n=r['rows']
 full=LanceFileReader(str(p)).read_all().to_table()
 for cols in [['id','size'],['line'],['vec','line'],['id','line','size','vec']]:
  common=set(range(n+1))
  for c in cols:common&={0,*[y for x,y,z in by[c][0]]}
  common=sorted(common);covers=[(common[i],common[i+1])for i in range(len(common)-1)]
  lo,hi=min(covers,key=lambda q:q[1]-q[0])
  # An arbitrary 73-row request generally requires an enclosing shared complete-page interval.
  qlo,qhi=101,174;cover=(max(x for x in common if x<=qlo),min(x for x in common if x>=qhi))
  z=dict(name=r['name'],columns=cols,rows=n,common_boundaries=len(common),smallest_exact_rows=hi-lo,arbitrary_cover_rows=cover[1]-cover[0])
  if len(common)>2:
   b,ranges=project_rows(body,cols,lo,hi)
   with tempfile.NamedTemporaryFile(suffix='.lance') as tmp:
    tmp.write(b);tmp.flush();rd=LanceFileReader(tmp.name);assert rd.read_all().to_table().equals(full.select(cols).slice(lo,hi-lo)),(r['name'],cols,lo,hi)
   z.update(lo=lo,hi=hi,bytes=len(b),sha256=hashlib.sha256(b).hexdigest(),selected_payload=sum(x['bytes']for x in ranges))
  print(r['name'],','.join(cols),len(common),hi-lo,cover[1]-cover[0],z.get('bytes'),flush=True)
  results.append(z)
(d/'results.json').write_text(json.dumps(results,indent=2)+'\n')
