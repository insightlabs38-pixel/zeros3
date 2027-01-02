import collections as C,gzip,json,pathlib,hashlib,sqlite3,time
P=pathlib.Path(__file__).resolve().parents[2];o=pathlib.Path(__file__).parent/'out'
f=P/'fixtures/pypi4979/events.jsonl.gz'
rows=[json.loads(s) for s in gzip.open(f,'rt')];assert len(rows)==21559 and all(a['t']<=b['t'] for a,b in zip(rows,rows[1:]))
def adapt(i,e,side,nullable):
 k=e['project'] if side!='c' else e['v'];j=e['v'];v=j if side!='c' else e['t']%1000000000-500000000;g=e['project']
 if nullable:
  if i%29==0:k=None
  if i%31==0:j=None
  if i%17==0:v=None
  if i%43==0:g=None
 return i,k,j,e['t'],v,g
def add(a,b,sign=1):return tuple(x+sign*y for x,y in zip(a,b))
Z=(0,0,0)
def contribution(row,H,D):
 _,k,j,t,v,g=row
 a,b=H.get(k,Z),D.get(j,Z)
 w=a[0]*b[0];return (w,w if v is not None else 0,w*v if v is not None else 0,a[1]*b[0],a[2]*b[0],b[1]*a[0],b[2]*a[0])
def apply(G,row,v,sign=1):
 g=row[-1];z=add(G.get(g,(0,)*7),v,sign)
 assert z[0]>=0 and all(0<=z[i]<=z[0] for i in (1,3,5))
 if z[0]:G[g]=z
 else:
  assert z==(0,)*7;G.pop(g,None)
def wire(G):
 return sorted([(k,v[0],v[1],v[2] if v[1] else None,v[3],v[4] if v[3] else None,v[5],v[6] if v[5] else None)for k,v in G.items()],key=lambda x:(x[0] is not None,x[0] or ''))
def mod(m,r,side,sign,lo,hi):
 _,k,j,t,v,g=r
 if k is None or (side=='h' and (j is None or j<lo)) or (side=='c' and t>hi):return None
 z=add(m.get(k,Z),(1,int(v is not None),v or 0),sign)
 assert z[0]>=0 and 0<=z[1]<=z[0]
 if z[0]:m[k]=z
 else:assert z==Z;m.pop(k,None)
 return k
def whole(p,h,c,lo,hi):
 H,D,G={},{},{}
 for r in h:mod(H,r,'h',1,lo,hi)
 for r in c:mod(D,r,'c',1,lo,hi)
 for r in p:apply(G,r,contribution(r,H,D))
 return H,D,G
def oracle(p,h,c,lo,hi):
 db=sqlite3.connect(':memory:')
 for n,rs in [('p',p),('h',h),('c',c)]:
  db.execute(f'create table {n}(id int primary key,k,j,t,v,g)')
  db.executemany(f'insert into {n} values(?,?,?,?,?,?)',rs)
 db.executescript('create index hk on h(k,j);create index ck on c(k,t);')
 got=db.execute('select p.g,count(*),count(p.v),sum(p.v),count(h.v),sum(h.v),count(c.v),sum(c.v) from p join h on p.k=h.k join c on p.j=c.k where h.j>=? and c.t<=? group by p.g order by p.g',(lo,hi)).fetchall();db.close();return got
def digest(obj):return hashlib.sha256(json.dumps(obj,separators=(',',':')).encode()).hexdigest()
results=[]
for name,hpct,cpct,nullable in [('broad',500,1000,False),('selective',900,1000,False),('nullable',500,1000,True)]:
 p=[adapt(i,r,'p',nullable)for i,r in enumerate(rows[8192:12288],8192)]
 ht=[adapt(i,r,'h',nullable)for i,r in enumerate(rows)];ct=[adapt(i,r,'c',nullable)for i,r in enumerate(rows)]
 vs=sorted(r['v'] for r in rows);ts=sorted(r['t'] for r in rows);lo=vs[len(vs)*hpct//1000];hi=ts[min(len(ts)-1,len(ts)*cpct//1000)]
 ph=C.defaultdict(set);pc=C.defaultdict(set)
 for i,(_,k,j,*_) in enumerate(p):
  if k is not None:ph[k].add(i)
  if j is not None:pc[j].add(i)
 starts=[(2048,1024),(2304,1280),(2560,1536),(2816,1792),(3840,1792),(3840,2816),(7936,6912),(8960,7936),(9216,8192),(13312,12288),(14336,13312),(14336,15360),(14336,15360),(1024,512),(1280,768),(1024,512)]
 a,b=starts[0];H,D,G=whole(p,ht[a:a+6144],ct[b:b+6144],lo,hi);assert wire(G)==oracle(p,ht[a:a+6144],ct[b:b+6144],lo,hi)
 for cut,(na,nb) in enumerate(starts[1:],1):
  t0=time.perf_counter_ns();oldH,oldD={},{};nr=0
  for rs,old,new,m,prior,side in [(ht,a,na,H,oldH,'h'),(ct,b,nb,D,oldD,'c')]:
   # Windows can overlap, be identical, or be completely disjoint.
   if new>=old:
    removed=range(old,min(old+6144,new));added=range(max(old+6144,new),new+6144)
   else:
    removed=range(max(old,new+6144),old+6144);added=range(new,min(new+6144,old))
   for sign,ids in [(-1,removed),(1,added)]:
    nr+=len(ids)
    for i in ids:
     r=rs[i];k=r[1]
     if k is not None:prior.setdefault(k,m.get(k,Z))
     mod(m,r,side,sign,lo,hi)
  changedH={k for k,val in oldH.items() if H.get(k,Z)!=val};changedD={k for k,val in oldD.items() if D.get(k,Z)!=val}
  class Overlay:
   def __init__(self,prior,new):self.prior,self.new=prior,new
   def get(self,k,default):return self.prior.get(k,self.new.get(k,default))
  beforeH,beforeD=Overlay(oldH,H),Overlay(oldD,D)
  affected=set()
  for k in changedH:affected.update(ph.get(k,()))
  for k in changedD:affected.update(pc.get(k,()))
  for i in sorted(affected):apply(G,p[i],contribution(p[i],beforeH,beforeD),-1);apply(G,p[i],contribution(p[i],H,D),1)
  inc=time.perf_counter_ns()-t0
  a,b=na,nb;t0=time.perf_counter_ns();fh,fd,fg=whole(p,ht[a:a+6144],ct[b:b+6144],lo,hi);full=time.perf_counter_ns()-t0
  assert H==fh and D==fd and G==fg,(name,cut)
  got=wire(G)
  if cut in (1,4,7,10,12,13,15):assert got==oracle(p,ht[a:a+6144],ct[b:b+6144],lo,hi),(name,cut)
  rec=dict(cohort=name,cut=cut,dimension_delta_rows=nr,changed_h=len(changedH),changed_c=len(changedD),affected_guards=len(affected),full_guards=len(p),logical_join_rows=sum(x[1]for x in got),groups=len(got),incremental_ns=inc,full_ns=full,sqlite_checked=cut in (1,4,7,10,12,13,15),window_sha256=digest([[(r['id'],r['sha256'])for r in rows[a:a+6144]],[(r['id'],r['sha256'])for r in rows[b:b+6144]]]),result_sha256=digest(got))
  results.append(rec);print(rec,flush=True)
(o/'rolling.json').write_text(json.dumps(results,indent=2)+'\n')
