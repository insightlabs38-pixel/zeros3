"""Schema-directed original DuckDB checkpoint catalog prefix and table pointers."""
import pathlib,sys,json,struct,hashlib,duckdb,functools,operator
sha=lambda b:hashlib.sha256(b).hexdigest();MASK=(1<<64)-1
def chk(p):assert len(p)%8==0;return functools.reduce(operator.xor,((x[0]*0xbf58476d1ce4e5b9)&MASK for x in struct.iter_unpack('<Q',p)),5381)
class R:
 def __init__(self,b):self.b=b;self.i=0
 def peek(self):assert self.i+2<=len(self.b);return struct.unpack_from('<H',self.b,self.i)[0]
 def field(self,n):a=self.peek();assert a==n,(self.i,'field',n,a);self.i+=2
 def has(self,n):
  if self.peek()==n:self.i+=2;return True
  return False
 def end(self):self.field(65535)
 def u(self):
  n=0
  for j in range(10):
   assert self.i<len(self.b);x=self.b[self.i];self.i+=1;n|=(x&127)<<(7*j)
   if x<128:assert j<9 or x<=1;return n
  raise ValueError('uvar')
 def s(self):
  n=0
  for j in range(10):
   x=self.b[self.i];self.i+=1;n|=(x&127)<<(7*j)
   if x<128:return n-(1<<(7*(j+1))) if x&64 else n
  raise ValueError('svar')
 def boolean(self):
  x=self.b[self.i];self.i+=1;assert x in (0,1);return bool(x)
 def string(self):
  n=self.u();assert n<=len(self.b)-self.i and n<=1<<20;b=self.b[self.i:self.i+n];self.i+=n;return b.decode('utf-8')
 def list(self,fn):
  n=self.u();assert n<=10000;return [fn() for _ in range(n)]
 def opt(self,n,fn,default=None):return fn() if self.has(n) else default
 def prop(self,n,fn):self.field(n);return fn()
 def nullable(self,fn):return fn() if self.boolean() else None
 def meta(self):
  p=self.opt(100,self.u,0);o=self.opt(101,self.u,0);self.end();return dict(pointer=p,offset=o)
 def block(self):
  p=self.prop(100,self.s);o=self.opt(101,self.u,0);self.end();return dict(block=p,offset=o)
 def qual(self):
  x=self.opt(100,lambda:self.list(self.string),[]);self.end();return x
 def depentry(self):
  t=self.prop(100,self.u);schema=self.opt(101,self.string,'');name=self.opt(102,self.string,'');path=self.opt(103,lambda:self.list(self.string),[]);tab=self.opt(104,self.string,'');self.end();return dict(type=t,schema=schema,name=name,path=path,table=tab)
 def dep(self):
  x=self.prop(100,self.depentry);c=self.opt(101,self.string,'')
  if self.has(102):self.opt(100,self.u,0);self.end()
  self.end();return dict(entry=x,catalog=c)
 def deps(self):
  x=self.prop(100,lambda:self.list(self.dep));self.end();return x
 def lt(self):
  t=self.prop(100,self.u);info=None
  if self.has(101):
   assert self.boolean();kind=self.prop(100,self.u);alias=self.opt(101,self.string,'');assert self.peek() not in (102,103);info=dict(kind=kind,alias=alias)
   if kind==2:info['precision']=self.opt(200,self.u,0);info['scale']=self.opt(201,self.u,0)
   elif kind==3:info['collation']=self.opt(200,self.string,'')
   elif kind==4:info['child']=self.prop(200,self.lt)
   elif kind==5:
    def pair():
     name=self.prop(0,self.string);t=self.prop(1,self.lt);self.end();return dict(name=name,type=t)
    info['children']=self.opt(200,lambda:self.list(pair),[])
   elif kind==9:info['child']=self.prop(200,self.lt);info['size']=self.prop(201,self.u)
   else:assert kind==1,(self.i,'type info',kind)
   self.end()
  self.end();return dict(id=t,info=info)
 def col(self):
  name=self.opt(100,self.string,'');t=self.prop(101,self.lt);assert self.peek()!=102;cat=self.prop(103,self.u);comp=self.prop(104,self.u);self.end();return dict(name=name,type=t,category=cat,compression=comp)
 def cols(self):
  a=self.opt(100,lambda:self.list(self.col),[]);self.end();return a
 def create(self,kind):
  assert self.boolean();assert self.prop(100,self.u)==kind
  catalog=self.opt(101,self.string,'');schema=self.opt(102,self.string,'');self.opt(103,self.boolean,False);self.opt(104,self.boolean,False);self.prop(105,self.u);self.opt(106,self.string,'');assert self.peek() not in (107,108);deps=self.opt(109,self.deps,[]);self.opt(110,self.string,'');q=self.opt(111,self.qual,[])
  if kind==2:assert self.peek()==65535;name=schema or (q[-2] if q and q[-1]=='' else q[-1]);cols=[]
  elif kind==1:name=self.opt(200,self.string,q[-1] if q else '');cols=self.prop(201,self.cols);assert self.peek()==65535
  else:raise ValueError('catalog entry')
  self.end();return dict(kind=kind,name=name,catalog=catalog,schema=schema,qualified=q,dependencies=deps,columns=cols)
 def allocator(self):
  s=self.opt(100,self.u,0);ids=self.opt(101,lambda:self.list(self.u),[]);blocks=self.opt(102,lambda:self.list(self.block),[]);counts=self.opt(103,lambda:self.list(self.u),[]);sizes=self.opt(104,lambda:self.list(self.u),[]);free=self.opt(105,lambda:self.list(self.u),[]);self.end();return dict(segmentSize=s,ids=ids,blocks=blocks,counts=counts,sizes=sizes,free=free)
 def value(self):
  t=self.prop(100,self.lt);null=self.prop(101,self.boolean);v=None
  if not null:
   fn={10:self.boolean,11:self.s,12:self.s,13:self.s,14:self.s,25:self.string,28:self.u,29:self.u,30:self.u,31:self.u}.get(t['id']);assert fn is not None,(self.i,t);v=self.prop(102,fn)
  self.end();return dict(type=t,value=v)
 def options(self):
  def kv():
   k=self.prop(0,self.string);v=self.prop(1,self.value);self.end();return dict(key=k,value=v)
  return self.list(kv)
 def indexinfo(self):
  name=self.opt(100,self.string,'');root=self.opt(101,self.u,0);a=self.opt(102,lambda:self.list(self.allocator),[]);opts=self.opt(103,self.options,[]);self.end();return dict(name=name,root=root,allocators=a,options=opts)
def root_bytes(z):
 hs=[z[i*4096:(i+1)*4096] for i in range(3)];assert all(struct.unpack_from('<Q',h)[0]==chk(h[8:]) for h in hs);a=max([struct.unpack_from('<7Q',h,8) for h in hs[1:]],key=lambda a:a[0]);ptr=a[1];bs=a[4];slot=((bs-8)//64)//8*8;seen=set();data=bytearray()
 while ptr!=MASK:
  bid=ptr&((1<<56)-1);idx=ptr>>56;assert bid<a[3] and idx<64 and ptr not in seen;seen.add(ptr);b=z[12288+bid*bs:12288+(bid+1)*bs];assert struct.unpack_from('<Q',b)[0]==chk(b[8:]);p=b[8+idx*slot:8+(idx+1)*slot];ptr=struct.unpack_from('<Q',p)[0];data+=p[8:]
 return bytes(data)
def type_str(a):
 t=a['id'];i=a['info'];m={10:'BOOLEAN',11:'TINYINT',12:'SMALLINT',13:'INTEGER',14:'BIGINT',21:'DECIMAL',22:'FLOAT',23:'DOUBLE',25:'VARCHAR',28:'UTINYINT',30:'UINTEGER',50:'HUGEINT',100:'STRUCT',101:'LIST'}
 base=m[t]
 if i:
  if i['kind']==2:return f"DECIMAL({i['precision']},{i['scale']})"
  if i['kind']==4:return type_str(i['child'])+'[]'
  if i['kind']==5:return 'STRUCT('+', '.join(x['name']+' '+type_str(x['type']) for x in i['children'])+')'
 return base
out=[]
ordinary=pathlib.Path(sys.argv[1]);rows=[]
for manifest, filename in [('studies/4724/out/source.json','strings.duckdb'),('studies/4734/out/source.json','rle.duckdb')]:
 a=json.load(open(manifest)); a['profile']=filename; a['file']=filename;rows.append(a)
for a in rows:
 z=(ordinary/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];r=R(root_bytes(z));count=r.prop(100,r.u);entries=[];unknown=None
 for _ in range(count):
  start=r.i;kind=r.prop(99,r.u)
  if kind not in (1,2):unknown=dict(kind=kind,offset=start);break
  x=r.prop(100,lambda:r.create(kind))
  if kind==1:
   x['tablePointer']=r.prop(101,r.meta);x['totalRows']=r.prop(102,r.u);x['oldIndexPointers']=r.opt(103,lambda:r.list(r.block),[]);x['indexes']=r.opt(104,lambda:r.list(r.indexinfo),[]);x['nextRowID']=r.opt(105,r.u,x['totalRows'])
  r.end();entries.append(x)
 if unknown is None:r.end()
 c=duckdb.connect(str(ordinary/a['file']),read_only=True);external={}
 for x in entries:
  if x['kind']!=1:continue
  q=c.execute("select column_name,data_type from duckdb_columns() where table_name=? order by column_index",[x['name']]).fetchall();found=[(a['name'],type_str(a['type'])) for a in x['columns']];assert q==found,(a['profile'],x['name'],q,found);external[x['name']]=dict(visibleCount=c.execute('select count(*) from '+x['name']).fetchall()[0][0],maxRowID=c.execute('select max(rowid) from '+x['name']).fetchall()[0][0])
 c.close();out.append(dict(profile=a['profile'],sourceSHA=a['sourceSHA'],catalogCount=count,parsed=len(entries),entries=entries,firstUnsupported=unknown,consumedBytes=r.i,external=external))
print(json.dumps(dict(rows=out),separators=(',',':')))
