import pathlib,sys,json,struct,hashlib,duckdb,collections
sys.path.insert(0,str(pathlib.Path('studies/4739').resolve()))
from reference import Stats,readmeta,sha
p=pathlib.Path('studies/4737/reference.py').read_text();g={};exec(p[:p.index('\nout=[]')],g);R=g['R'];root_bytes=g['root_bytes']
def catalog(z):
 r=R(root_bytes(z));n=r.prop(100,r.u);tables=[]
 for _ in range(n):
  k=r.prop(99,r.u)
  if k not in (1,2):break
  x=r.prop(100,lambda:r.create(k))
  if k==1:
   x['tablePointer']=r.prop(101,r.meta);x['totalRows']=r.prop(102,r.u);r.opt(103,lambda:r.list(r.block),[]);r.opt(104,lambda:r.list(r.indexinfo),[]);r.opt(105,r.u,x['totalRows']);tables.append(x)
  r.end()
 return tables
V=2048
def decode(z,g):
 if not g['deletePointers']:return [],[],0
 # The row-version writer stores a vector of the chain slots; each recorded
 # offset is zero, meaning the MetadataReader begins after the next pointer.
 ps=g['deletePointers'];p=ps[0];b=readmeta(z,p['pointer'],max(8,p['offset']));i=0
 def take(n):
  nonlocal i
  assert n<=len(b)-i;x=b[i:i+n];i+=n;return x
 def u(n):return int.from_bytes(take(n),'little')
 count=u(8);assert 0<count<=(g['count']+V-1)//V;seen=set();deleted=[];forms=[]
 for _ in range(count):
  vector=u(8);assert vector not in seen and vector*V<g['count'];seen.add(vector);kind=u(1);n=min(V,g['count']-vector*V);flag=None;start=None
  if kind==2:local=[]
  elif kind==0:start=u(8);assert n==V;local=list(range(V))
  elif kind==1:
   start=u(8);flag=u(1)
   if flag==0:
    mask=take(V//8);local=[k for k in range(V) if mask[k//8]>>(k%8)&1]
   elif flag in (1,2):
    k=u(4);assert k<=V;v=[u(2) for _ in range(k)];assert v==sorted(set(v)) and all(x<V for x in v);local=v if flag==1 else sorted(set(range(V))-set(v))
   else:raise ValueError(flag)
   assert local and len(local)<V and all(x<n for x in local)
  else:raise ValueError(kind)
  if start is not None:assert start in (vector*V,g['start']+vector*V),(g,vector,start)
  deleted.extend(g['start']+vector*V+j for j in local);forms.append(dict(vector=vector,kind=kind,flag=flag,start=start,deleted=len(local)))
 return sorted(deleted),forms,i
def run(root,rows,old):
 out=[]
 for a in rows:
  z=(root/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];conn=duckdb.connect(str(root/a['file']),read_only=True);tables=[]
  for x in catalog(z):
   p=x['tablePointer'];b=readmeta(z,p['pointer'],p['offset']);q=Stats(b).table(x['columns']);groups=[];allRows=set()
   for rg in q['groups']:
    ds,forms,used=decode(z,rg);allRows.update(range(rg['start'],rg['start']+rg['count']));allRows.difference_update(ds);groups.append(dict(start=rg['start'],count=rg['count'],deleted=ds,forms=forms,consumed=used,pointers=rg['deletePointers']))
   sql=[x[0] for x in conn.execute('select rowid from "'+x['name']+'" order by rowid').fetchall()];assert sorted(allRows)==sql,(a['profile'],x['name'],len(allRows),len(sql));tables.append(dict(table=x['name'],visibleCount=len(sql),visibleSHA=sha(b''.join(struct.pack('<Q',x) for x in sql)),groups=groups))
  conn.close();out.append(dict(profile=a['profile'],sourceSHA=a['sourceSHA'],old=old,tables=tables))
 return out
out=run(pathlib.Path(sys.argv[1]),json.load(open('studies/4717/out/source.json'))['rows'],True)+run(pathlib.Path(sys.argv[2]),json.load(open('studies/4752/out/source.json')),False)
print(json.dumps(out,separators=(',',':')))
