import collections as C,heapq,json,pathlib,time,hashlib,sqlite3,gzip
P=pathlib.Path(__file__).resolve().parents[2];o=pathlib.Path(__file__).parent/'out'
# Reuse exact source adaptation, not prior aggregate computation.
d={'__file__':str(P/'studies/5530/rolling.py')};exec((P/'studies/5530/rolling.py').read_text().split('results=[]')[0],d)
rows=d['rows'];adapt=d['adapt']
class Bag:
 def __init__(self):self.c=C.Counter();self.lo=[];self.hi=[];self.rows=0;self.n=0;self.s=0
 def change(self,x,sign):
  self.rows+=sign;assert self.rows>=0
  if x is not None:
   self.n+=sign;self.s+=x*sign;assert 0<=self.n<=self.rows
   old=self.c[x];new=old+sign;assert new>=0
   if new:
    self.c[x]=new
    if not old:heapq.heappush(self.lo,x);heapq.heappush(self.hi,-x)
   else:self.c.pop(x,None)
   if len(self.lo)>2*len(self.c)+32 or len(self.hi)>2*len(self.c)+32:
    self.lo=list(self.c);self.hi=[-x for x in self.c];heapq.heapify(self.lo);heapq.heapify(self.hi)
 def stat(self):
  while self.lo and self.lo[0] not in self.c:heapq.heappop(self.lo)
  while self.hi and -self.hi[0] not in self.c:heapq.heappop(self.hi)
  assert bool(self.c)==bool(self.n) and len(self.lo)<=2*len(self.c)+32 and len(self.hi)<=2*len(self.c)+32
  return self.rows,self.n,self.s,self.lo[0] if self.lo else None,-self.hi[0] if self.hi else None
Z=(0,0,0,None,None)
def mod(m,r,side,sign,lo,hi):
 _,k,j,t,v,g=r
 if k is None or (side=='h' and (j is None or j<lo)) or(side=='c' and t>hi):return
 q=m.setdefault(k,Bag());q.change(v,sign)
 if not q.rows:assert q.stat()==Z;del m[k]
def maps(h,c,lo,hi):
 H,D={},{}
 for r in h:mod(H,r,'h',1,lo,hi)
 for r in c:mod(D,r,'c',1,lo,hi)
 return H,D
def stats(m):return {k:v.stat()for k,v in m.items()}
def contrib(row,H,D):
 _,k,j,t,v,g=row;a,b=H.get(k,Z),D.get(j,Z);w=a[0]*b[0]
 if not w:return None
 return w,((w if v is not None else 0,w*(v or 0),v,v),(a[1]*b[0],a[2]*b[0],a[3],a[4]),(b[1]*a[0],b[2]*a[0],b[3],b[4]))
class Group:
 def __init__(self):self.rows=0;self.ns=[0]*3;self.s=[0]*3;self.mins=[Bag()for _ in range(3)];self.maxs=[Bag()for _ in range(3)]
 def change(self,x,sgn):
  w,ss=x;self.rows+=sgn*w;assert self.rows>=0
  for i,(n,s,m,M)in enumerate(ss):
   self.ns[i]+=sgn*n;self.s[i]+=sgn*s;assert 0<=self.ns[i]<=self.rows
   if n:self.mins[i].change(m,sgn);self.maxs[i].change(M,sgn)
 def wire(self):
  out=[self.rows]
  for i in range(3):
   m=self.mins[i].stat();M=self.maxs[i].stat()
   assert bool(m[1])==bool(self.ns[i])==bool(M[1])
   out += [self.ns[i],self.s[i] if self.ns[i] else None,m[3],M[4]]
  return tuple(out)
def apply(G,key,x,sgn):
 if x is None:return
 g=G.setdefault(key,Group());g.change(x,sgn)
 if not g.rows:
  assert g.wire()==(0,0,None,None,None,0,None,None,None,0,None,None,None);del G[key]
def wire(G):return sorted([(k,*v.wire())for k,v in G.items()],key=lambda x:(x[0] is not None,x[0] or ''))
def oracle(p,h,c,lo,hi):
 db=sqlite3.connect(':memory:')
 for n,rs in [('p',p),('h',h),('c',c)]:
  db.execute(f'create table {n}(id int primary key,k,j,t,v,g)');db.executemany(f'insert into {n} values(?,?,?,?,?,?)',rs)
 db.executescript('create index hk on h(k,j);create index ck on c(k,t);')
 sql='select p.g,count(*),'+','.join(f'{op}({a}.v)'for a in ('p','h','c')for op in ('count','sum','min','max'))+' from p join h on p.k=h.k join c on p.j=c.k where h.j>=? and c.t<=? group by p.g order by p.g'
 got=db.execute(sql,(lo,hi)).fetchall();db.close();return got
def digest(x):return hashlib.sha256(json.dumps(x,separators=(',',':')).encode()).hexdigest()
results=[]
for name,pct,nullable in [('broad',500,False),('selective',900,False),('nullable',500,True)]:
 p=[adapt(i,r,'p',nullable)for i,r in enumerate(rows[8192:12288],8192)]
 ht=[adapt(i,r,'h',nullable)for i,r in enumerate(rows)];ct=[adapt(i,r,'c',nullable)for i,r in enumerate(rows)]
 lo=sorted(r['v']for r in rows)[len(rows)*pct//1000];hi=max(r['t']for r in rows)
 ph=C.defaultdict(set);pc=C.defaultdict(set)
 for i,(_,k,j,*_)in enumerate(p):
  if k is not None:ph[k].add(i)
  if j is not None:pc[j].add(i)
 starts=[(2048,1024),(2304,1280),(2560,1536),(2816,1792),(3840,1792),(3840,2816),(7936,6912),(8960,7936),(9216,8192),(13312,12288),(14336,13312),(14336,15360),(14336,15360),(1024,512),(1280,768),(1024,512)]
 a,b=starts[0];H,D=maps(ht[a:a+6144],ct[b:b+6144],lo,hi);hs,ds=stats(H),stats(D);G={}
 for r in p:apply(G,r[-1],contrib(r,hs,ds),1)
 assert wire(G)==oracle(p,ht[a:a+6144],ct[b:b+6144],lo,hi)
 for cut,(na,nb)in enumerate(starts[1:],1):
  start=time.perf_counter_ns();priorH,priorD={},{};nr=0
  for rs,old,new,m,prior,side in [(ht,a,na,H,priorH,'h'),(ct,b,nb,D,priorD,'c')]:
   if new>=old:removed=range(old,min(old+6144,new));added=range(max(old+6144,new),new+6144)
   else:removed=range(max(old,new+6144),old+6144);added=range(new,min(new+6144,old))
   for sign,ids in [(-1,removed),(1,added)]:
    nr+=len(ids)
    for i in ids:
     r=rs[i];k=r[1]
     if k is not None and k not in prior:prior[k]=m[k].stat() if k in m else Z
     mod(m,r,side,sign,lo,hi)
  ch= {k:H[k].stat() if k in H else Z for k in priorH};cd={k:D[k].stat() if k in D else Z for k in priorD}
  affected=set()
  for k,val in ch.items():
   if val!=priorH[k]:affected.update(ph.get(k,()))
  for k,val in cd.items():
   if val!=priorD[k]:affected.update(pc.get(k,()))
  for i in sorted(affected):apply(G,p[i][-1],contrib(p[i],hs,ds),-1)
  for m,chx in [(hs,ch),(ds,cd)]:
   for k,val in chx.items():
    if val[0]:m[k]=val
    else:m.pop(k,None)
  for i in sorted(affected):apply(G,p[i][-1],contrib(p[i],hs,ds),1)
  elapsed=time.perf_counter_ns()-start;a,b=na,nb;fh,fd=maps(ht[a:a+6144],ct[b:b+6144],lo,hi);fhs,fds=stats(fh),stats(fd);assert hs==fhs and ds==fds
  full={}
  for r in p:apply(full,r[-1],contrib(r,fhs,fds),1)
  got=wire(G);assert got==wire(full),(name,cut)
  if cut in (1,5,7,8,10,13,15):assert got==oracle(p,ht[a:a+6144],ct[b:b+6144],lo,hi),(name,cut)
  bags=list(H.values())+list(D.values())+[b for g in G.values()for b in g.mins+g.maxs];heapEntries=sum(len(b.lo)+len(b.hi)for b in bags);distinct=sum(len(b.c)for b in bags)
  rec=dict(cohort=name,cut=cut,dimension_delta=nr,affected=len(affected),logical_rows=sum(x[1]for x in got),groups=len(got),heap_entries=heapEntries,distinct_values=distinct,retained_bags=len(bags),elapsed_ns=elapsed,sqlite_checked=cut in (1,5,7,8,10,13,15),result_sha256=digest(got));results.append(rec);print(rec,flush=True)
(o/'extrema.json').write_text(json.dumps(results,indent=2)+'\n')
