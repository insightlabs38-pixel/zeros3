import sqlite3,gzip,json,collections,random,sys,time
src=sys.argv[1];mode=sys.argv[2];data=[json.loads(x)for x in gzip.open(src,'rt')];assert len(data)==21559
# Exact SQL semantics: nullable join extension, nullable numeric payload.
def row(i):
 a=data[i];f=a['filename'];ext=f.rsplit('.',1)[-1] if '.'in f else ''
 if mode=='filename':ext=f
 elif mode=='sizeband':ext=str(a['v']//65536)
 elif mode=='day':ext=str(a['t']//86400000000)
 elif mode!='extension':raise ValueError(mode)
 return(a['project'],None if i%97==0 else ext,None if i%53==0 else a['v'])
def state():
 return collections.defaultdict(lambda:[0,0,0])
def add(st,r,sign):
 p,k,v=r;s=st[p,k];s[0]+=sign
 if v is not None:s[1]+=sign;s[2]+=v*sign
 assert s[0]>=0 and 0<=s[1]<=s[0] and (s[0]or not(s[1]or s[2]))
 if not s[0]:del st[p,k]
def delta(st,r,sign):
 p,k,v=r;s=st[p,k];s[0]+=sign
 if v is not None:s[1]+=sign;s[2]+=v*sign
def plus(a,b):return tuple(x+y for x,y in zip(a,b))
def sub(a,b):return tuple(x-y for x,y in zip(a,b))
zero=(0,0,0)
def mul(a,b):return(a[0]*b[0],a[1]*b[1],a[2]*b[1]+a[1]*b[2])
def joinval(k,a,b,left):
 if k[1]is None:b=zero
 if left and b[0]==0:return(a[0],0,0)
 return mul(a,b)
def full(L,R,left):
 g=collections.defaultdict(lambda:zero)
 for k,a in L.items():g[k[0]]=plus(g[k[0]],joinval(k,a,R.get(k,zero),left))
 return {p:v for p,v in g.items()if v[0]}
def sql(c,left):
 rows=c.execute('select l.p,count(*),count(l.v+r.v),sum(l.v+r.v) from l '+('left join'if left else 'join')+' r on l.p=r.p and l.k=r.k group by l.p order by l.p').fetchall()
 return {p:(n,nn,v or 0)for p,n,nn,v in rows}
def update(c,table,active,st,chosen,epoch,offset):
 changes=state()
 for j,k in enumerate(chosen):
  old=active[k];add(st,old,-1);delta(changes,old,-1)
  if epoch==3 or (epoch==5 and j%5==0):del active[k];c.execute('delete from '+table+' where id=?',(k,));continue
  nxt=row((offset+epoch*211+j*17)%len(data));active[k]=nxt;add(st,nxt,1);delta(changes,nxt,1);c.execute('update '+table+' set p=?,k=?,v=? where id=?',(*nxt,k))
 if epoch==4:
  for j in range(16):
   k=50000+offset+j;nxt=row((offset+1000+j)%len(data));active[k]=nxt;add(st,nxt,1);delta(changes,nxt,1);c.execute('insert into '+table+' values(?,?,?,?)',(k,*nxt))
 return {k:tuple(v)for k,v in changes.items()if any(v)}
def factsql(c,left):
 q="""with a as (select p,k,count(*) n,count(v) nn,sum(v) s from l group by p,k),
 b as (select p,k,count(*) n,count(v) nn,sum(v) s from r group by p,k)
 select a.p,sum(a.n*coalesce(b.n,1)),sum(a.nn*coalesce(b.nn,0)),
 sum(case when a.nn>0 and coalesce(b.nn,0)>0 then a.s*b.nn+a.nn*b.s else null end)
 from a """+('left join 'if left else 'join ')+"b on a.p=b.p and a.k=b.k group by a.p order by a.p"
 return {p:(n,nn,v or 0)for p,n,nn,v in c.execute(q)}
def statebytes(st):
 return sum(len(p.encode())+(len(k.encode())if k is not None else 0)+1+24 for p,k in st)
rng=random.Random(5669)
for leftN,rightN in ((4096,4096),):
 c=sqlite3.connect(':memory:');L,R=state(),state();LA={i:row(i)for i in range(leftN)};RA={i:row(leftN//2+i)for i in range(rightN)}
 for table,d,s in [('l',LA,L),('r',RA,R)]:
  c.execute('create table '+table+'(id integer primary key,p text,k text,v integer)')
  c.execute('create index '+table+'idx on '+table+'(p,k)')
  c.executemany('insert into '+table+' values(?,?,?,?)',((i,*v)for i,v in d.items()))
  for v in d.values():add(s,v,1)
 c.commit();answers=[full(L,R,x)for x in (False,True)]
 for epoch in range(6):
  if epoch:
   oldL={k:tuple(v)for k,v in L.items()};oldR={k:tuple(v)for k,v in R.items()}
   size=[0,16,64,16,64,256][epoch]
   lk=sorted(LA);rk=sorted(RA);ls=lk[:size]if epoch<3 else rng.sample(lk,min(size,len(lk)));rs=rk[:size]if epoch<3 else rng.sample(rk,min(size,len(rk)))
   c.execute('begin');dl=update(c,'l',LA,L,ls,epoch,10000);dr=update(c,'r',RA,R,rs,epoch,15000);c.commit()
   changed=dl.keys()|dr.keys();cross=0;started=time.monotonic_ns()
   for k in changed:
    a,b=oldL.get(k,zero),oldR.get(k,zero);x,y=dl.get(k,zero),dr.get(k,zero);u,v=L.get(k,zero),R.get(k,zero)
    assert plus(a,x)==tuple(u) and plus(b,y)==tuple(v)
    if k[1]is not None:
     # Both evaluation orders include the cross delta exactly once.
     v0=plus(mul(x,b),mul(u,y));v1=plus(mul(a,y),mul(x,v))
     v2=plus(plus(mul(x,b),mul(a,y)),mul(x,y));assert v0==v1==v2==sub(mul(u,v),mul(a,b))
     cross+=abs(mul(x,y)[0])
    for i,left in enumerate((False,True)):
     d=sub(joinval(k,u,v,left),joinval(k,a,b,left));p=k[0];n=plus(answers[i].get(p,zero),d)
     if n[0]:answers[i][p]=n
     else:assert n==zero;answers[i].pop(p,None)
   delta_ns=time.monotonic_ns()-started
  else:changed=L.keys()|R.keys();cross=0;delta_ns=0;ls=rs=[]
  for i,left in enumerate((False,True)):
   t=time.monotonic_ns();q=sql(c,left);sql_ns=time.monotonic_ns()-t
   st=time.monotonic_ns(); fq=factsql(c,left);factor_ns=time.monotonic_ns()-st
   assert answers[i]==q==fq==full(L,R,left),(mode,leftN,rightN,epoch,left,answers[i],q,fq)
   print('mode',mode,'base',leftN,rightN,'epoch',epoch,'left',int(left),'rows',len(LA),len(RA),'inputEdits',len(ls),len(rs),'distinctKeys',len(L),len(R),'touched',len(changed),'absCrossCount',cross,'joinRows',sum(x[0]for x in q.values()),'deltaNs',delta_ns,'directSQLNs',sql_ns,'preaggregatedSQLNs',factor_ns,'stateLogicalB',statebytes(L)+statebytes(R),'exact',flush=True)
 c.close()
print('sqlite',sqlite3.sqlite_version,'seed5669 all exact')
