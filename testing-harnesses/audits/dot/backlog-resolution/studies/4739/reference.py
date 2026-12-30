"""Read typed original table statistics; stop on unsupported sample rather than scanning."""
import hashlib,struct,json,pathlib,sys
from explore import readmeta,sha
# Import the exact earlier reader class definitions without executing their fixture loop.
source=pathlib.Path('studies/4737/reference.py').read_text();exec(source[:source.index('\nout=[]')],globals())
class Stats(R):
 def take(self,n):assert 0<=n<=len(self.b)-self.i;b=self.b[self.i:self.i+n];self.i+=n;return b
 def blob(self,n):assert self.u()==n;return self.take(n)
 def numeric(self,t):
  kind=t['id']; fn={10:self.boolean,11:self.s,12:self.s,13:self.s,14:self.s,21:self.s,22:lambda:self.take(4).hex(),23:lambda:self.take(8).hex(),28:self.u,29:self.u,30:self.u,31:self.u,50:lambda:[self.s(),self.u()]}[kind]
  has=self.prop(100,self.boolean);v=self.prop(101,fn) if has else None;self.end();return v
 def base(self,t):
  hn=self.prop(100,self.boolean);hv=self.prop(101,self.boolean);d=self.prop(102,self.u);self.field(103);kind=t['id'];data={}
  if kind in (10,11,12,13,14,21,22,23,28,29,30,31,50):
   data['min']=self.prop(200,lambda:self.numeric(t));data['max']=self.prop(201,lambda:self.numeric(t))
  elif kind==25:
   if self.has(200):
    data.update(min=self.blob(8).hex(),max=self.prop(201,lambda:self.blob(8)).hex(),unicode=self.prop(202,self.boolean),hasLength=self.prop(203,self.boolean),maxLength=self.prop(204,self.u))
   else:
    data['maxLength']=self.opt(204,self.u);data['minMax']=self.opt(205,lambda:self.blob(24).hex());data['packed']=self.prop(206,self.u);data['totalLength']=self.opt(207,self.u)
  elif kind==101:data['child']=self.prop(200,lambda:self.base(t['info']['child']))
  elif kind==100:
   self.field(200);children=t['info']['children'];assert self.u()==len(children);data['children']=[self.base(x['type']) for x in children]
  else:raise ValueError(('unsupported type',kind))
  self.end();self.end();return dict(hasNull=hn,hasValue=hv,distinct=d,data=data)
 def hll(self):
  kind=self.prop(100,self.u);assert kind==2;data=self.prop(101,lambda:self.blob(64));assert max(data)<=59;self.end();return dict(type=kind,registerSHA=sha(data),registers=list(data))
 def distinct(self):
  sample=self.opt(100,self.u,0);total=self.opt(101,self.u,0);h=self.opt(102,lambda:self.nullable(self.hll));self.end();return dict(sampleCount=sample,totalCount=total,log=h)
 def colstat(self,t):
  assert self.boolean();base=self.prop(100,lambda:self.base(t));d=self.opt(101,lambda:self.nullable(self.distinct));self.end();return dict(base=base,distinctEstimate=d)
 def rowgroup(self):
  start=self.prop(100,self.u);count=self.prop(101,self.u);ptrs=self.prop(102,lambda:self.list(self.meta));deletes=self.prop(103,lambda:self.list(self.meta));has=self.opt(104,self.boolean,False);extra=self.opt(105,lambda:self.list(self.u),[]);per=self.opt(106,self.boolean,False);perBlocks=self.opt(107,lambda:self.list(self.u),[]);self.end();return dict(start=start,count=count,dataPointers=ptrs,deletePointers=deletes,hasBlocks=has,extra=extra,perColumn=per,perBlocks=perBlocks)
 def table(self,cols):
  self.field(100);assert self.u()==len(cols);a=[self.colstat(c['type']) for c in cols];sample=self.opt(101,self.boolean)
  # Observed empty reservoir (no reservoir chunk), explicit source grammar.
  if sample:
   if self.has(100):
    assert self.boolean(); self.opt(100,self.u,0); self.prop(101,lambda:self.take(8).hex()); self.opt(102,self.u,0); self.opt(103,self.u,0);self.opt(104,self.u,0);assert self.peek()!=105;self.end()
   kind=self.prop(101,self.u);assert kind==1;self.opt(102,self.boolean,False);self.opt(200,self.u,0)
   if self.has(201):return dict(columns=a,unsupportedSample=True,position=self.i)
   self.end()
  self.end();n=struct.unpack('<Q',self.take(8))[0];assert n<=10000;return dict(columns=a,unsupportedSample=False,rowGroups=n,groups=[self.rowgroup() for _ in range(n)],position=self.i)
if __name__=='__main__':
 root=pathlib.Path(sys.argv[1]);rows=json.load(open('studies/4738/out/reference.json'))['rows'];out=[]
 for r in rows:
  z=(root/r['profile']).read_bytes();assert sha(z)==r['sourceSHA'];c=duckdb.connect(str(root/r['profile']),read_only=True)
  for x in r['entries']:
   if x['kind']!=1:continue
   p=x['tablePointer'];b=readmeta(z,p['pointer'],p['offset']);s=Stats(b);result=s.table(x['columns']); groups=result['groups']; assert all(len(g['dataPointers'])==len(x['columns']) for g in groups); assert sum(g['count'] for g in groups)==x['totalRows']; ext=[]
   for col, stat in zip(x['columns'],result['columns']):
    name='"'+col['name'].replace('"','""')+'"'; table='"'+x['name'].replace('"','""')+'"'; d=stat['base']['data']; kind=col['type']['id']; q=c.execute(f'select count(*)-count({name}), min({name}), max({name}) from {table}').fetchone();assert (q[0]>0)==stat['base']['hasNull'];
    if kind==25:
     lengths=c.execute(f'select max(octet_length(encode({name}))), sum(octet_length(encode({name}))) from {table}').fetchone();assert lengths==(d['maxLength'],d['totalLength']); ext.append(dict(name=col['name'],nulls=q[0],lengths=lengths))
    else:
     lo,hi=d['min'],d['max'];
     if kind==50:lo,hi=[(v[0]<<64)+v[1] for v in (lo,hi)]
     if kind in (22,23): lo,hi=[struct.unpack('<f' if kind==22 else '<d',bytes.fromhex(v))[0] for v in (lo,hi)]
     assert (lo,hi)==q[1:];ext.append(dict(name=col['name'],nulls=q[0],min=lo,max=hi))
   result['external']=ext;out.append(dict(profile=r['profile'],table=x['name'],receipt=result,nextBytes=b[s.i:s.i+40].hex()))
  c.close()
 print(json.dumps(out,separators=(',',':')))
