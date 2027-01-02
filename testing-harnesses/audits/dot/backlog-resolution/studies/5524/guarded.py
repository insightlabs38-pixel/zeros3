import pathlib,gzip,json,sqlite3,collections,hashlib,time,statistics
P=pathlib.Path(__file__).resolve().parents[2];out=pathlib.Path(__file__).parent/'out'
f=P/'fixtures/pypi4979/events.jsonl.gz';rows=[json.loads(x)for x in gzip.open(f,'rt')]
assert len(rows)==21559
class Stat:
 __slots__=('rows','n','s','min','max')
 def __init__(self):self.rows=0;self.n=0;self.s=0;self.min=None;self.max=None
 def add(self,v,w=1):
  assert w>=0;self.rows+=w
  if v is not None and w:
   self.n+=w;self.s+=v*w;self.min=v if self.min is None else min(self.min,v);self.max=v if self.max is None else max(self.max,v)
 def merge(self,a,w=1):
  assert w>=0;self.rows+=a.rows*w;self.n+=a.n*w;self.s+=a.s*w
  if a.n and w:
   self.min=a.min if self.min is None else min(self.min,a.min);self.max=a.max if self.max is None else max(self.max,a.max)
 def wire(self):return self.n,self.s if self.n else None,self.min,self.max
def adapt(src,side,control=False):
 r=[]
 for i,e in enumerate(src):
  project=e['project'];v=e['v'];t=e['t']
  val=v if side!='c'else t%1000000000-500000000
  group=project
  if control:
   if i%29==0:project=None
   if i%31==0:v=None
   if i%17==0:val=None
   if i%43==0:group=None
  r.append((i,project,v,t,val,group))
 return r
def mh(h,low):
 m={}
 for _,k,v,t,x,g in h:
  if v is not None and v>=low and k is not None:m.setdefault(k,Stat()).add(x)
 return m
def mc(c,high):
 m={}
 for _,k,v,t,x,g in c:
  if v is not None and t<=high:m.setdefault(v,Stat()).add(x)
 return m
def startGroup(m,g):
 if g not in m:m[g]=[0,Stat(),Stat(),Stat()]
 return m[g]
def factor(p,h,c,low,high,shape):
 C=mc(c,high);G={};work={'source_rows':len(p)+len(h)+len(c),'c_keys':len(C),'central_matched':0,'logical_intermediate':0}
 if shape=='star':
  H=mh(h,low);work['h_keys']=len(H)
  for _,k,v,t,x,g in p:
   a,b=H.get(k),C.get(v)
   if a is None or b is None:continue
   w=a.rows*b.rows;z=startGroup(G,g);z[0]+=w;z[1].add(x,w);z[2].merge(a,b.rows);z[3].merge(b,a.rows);work['central_matched']+=1;work['logical_intermediate']+=w
 else:
  H={}
  for _,k,v,t,x,g in h:
   if k is None or v is None or v<low:continue
   z=C.get(v)
   if z is None:continue
   state=H.get(k)
   if state is None:state=[0,Stat(),Stat()];H[k]=state
   state[0]+=z.rows;state[1].add(x,z.rows);state[2].merge(z)
  work['h_keys']=len(H)
  for _,k,v,t,x,g in p:
   a=H.get(k)
   if a is None:continue
   w,ha,ca=a;z=startGroup(G,g);z[0]+=w;z[1].add(x,w);z[2].merge(ha);z[3].merge(ca);work['central_matched']+=1;work['logical_intermediate']+=w
 out=[]
 for key,z in G.items():
  assert all(s.rows==z[0]for s in z[1:]);out.append((key,z[0],*z[1].wire(),*z[2].wire(),*z[3].wire()))
 out.sort(key=lambda x:(x[0]is not None,x[0]or ''));work['groups']=len(out);return out,work
def oracle(db,low,high,shape):
 join='p.project=h.project join c on p.v=c.v' if shape=='star'else'p.project=h.project join c on h.v=c.v'
 sql='select p.g,count(*),'+','.join(f'{op}({a}.val)'for a in('p','h','c')for op in('count','sum','min','max'))+' from p join h on '+join+' where h.v>=? and c.t<=? group by p.g order by p.g'
 return db.execute(sql,(low,high)).fetchall()
def database(p,h,c):
 db=sqlite3.connect(':memory:')
 for name,rs in (('p',p),('h',h),('c',c)):
  db.execute(f'create table {name}(id integer primary key,project text,v integer,t integer,val integer,g text)')
  db.executemany(f'insert into {name} values(?,?,?,?,?,?)',rs)
 db.executescript('create index hp on h(project,v); create index hv on h(v);create index cv on c(v,t);create index pp on p(project);')
 return db
h0=rows[2048:8192];c0=rows[1024:7168];hv=sorted(x['v']for x in h0);ct=sorted(x['t']for x in c0)
cases=[('near',990,950,False),('broad',750,250,False),('held04',650,350,False),('held06',250,500,False),('nullable',750,250,True)]
outRows=[]
for shape in ('star','chain'):
 for name,hpct,cpct,control in cases:
  p0=rows[:4096]if shape=='star'else rows[:1024]
  p,h,c=adapt(p0,'p',control),adapt(h0,'h',control),adapt(c0,'c',control)
  lo=hv[min(len(hv)-1,len(hv)*hpct//1000)];hi=ct[min(len(ct)-1,len(ct)*cpct//1000)]
  start=time.perf_counter_ns();expected,work=factor(p,h,c,lo,hi,shape);elapsed=time.perf_counter_ns()-start
  db=database(p,h,c);start=time.perf_counter_ns();actual=oracle(db,lo,hi,shape);ordinary=time.perf_counter_ns()-start;db.close()
  assert expected==actual,(shape,name,len(expected),len(actual))
  assert sum(x[1]for x in actual)==work['logical_intermediate']
  res={'shape':shape,'cohort':name,'nullable_control':control,**work,'factor_reference_ns':elapsed,'sqlite_reference_ns':ordinary,'exact_result_sha256':hashlib.sha256(json.dumps(actual,separators=(',',':')).encode()).hexdigest()}
  outRows.append(res);print(res,flush=True)
(out/'guarded.json').write_text(json.dumps(outRows,indent=2)+'\n')
