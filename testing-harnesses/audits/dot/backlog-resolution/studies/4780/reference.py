import pathlib,sys,json,struct,duckdb,hashlib
p=pathlib.Path('studies/4737/reference.py').read_text();g={};exec(p[:p.index('\nout=[]')],g);R=g['R'];root_bytes=g['root_bytes'];sha=g['sha'];types=g['type_str']
class Index(R):
 def expression(self):
  assert self.boolean();kind=self.prop(100,self.u);ty=self.prop(101,self.u);assert kind==4 and ty==203;alias=self.opt(102,self.string,'');location=self.opt(103,self.u);length=self.opt(104,self.u,0);names=self.opt(200,lambda:self.list(self.string),[]);self.end();return dict(kind=kind,type=ty,alias=alias,location=location,length=length,names=names)
 def createIndex(self):
  assert self.boolean();assert self.prop(100,self.u)==4;catalog=self.opt(101,self.string,'');schema=self.opt(102,self.string,'');self.opt(103,self.boolean,False);self.opt(104,self.boolean,False);self.prop(105,self.u);self.opt(106,self.string,'');deps=self.opt(109,self.deps,[]);self.opt(110,self.string,'');qualified=self.opt(111,self.qual,[]);name=self.opt(200,self.string,qualified[-1] if qualified else '');table=self.opt(201,self.string,'');deprecated=self.opt(202,self.u);constraint=self.prop(203,self.u);expr=self.opt(204,lambda:self.list(self.expression),[]);scan=self.opt(205,lambda:self.list(self.lt),[]);names=self.opt(206,lambda:self.list(self.string),[]);columnIDs=self.opt(207,lambda:self.list(self.u),[]);opts=self.opt(208,self.options,[]);indexType=self.opt(209,self.string,'ART');self.end();return dict(name=name,table=table,catalog=catalog,schema=schema,qualified=qualified,constraint=constraint,expressions=expr,scanTypes=scan,names=names,columnIDs=columnIDs,options=opts,indexType=indexType)
root=pathlib.Path(sys.argv[1]);new=pathlib.Path(sys.argv[2]);out=[]
for a,loc,table,key in [(x,root,'fact','id') for x in json.load(open('studies/4717/out/source.json'))['rows']]+[(x,new,'t','k') for x in json.load(open('studies/4773/out/source.json'))]:
 z=(loc/a['file']).read_bytes();assert sha(z)==a['sourceSHA'];r=Index(root_bytes(z));count=r.prop(100,r.u);entries=[];tables=[]
 for _ in range(count):
  kind=r.prop(99,r.u)
  if kind in (1,2):
   v=r.prop(100,lambda:r.create(kind))
   if kind==1:
    v['tablePointer']=r.prop(101,r.meta);v['totalRows']=r.prop(102,r.u);r.opt(103,lambda:r.list(r.block),[]);v['indexes']=r.opt(104,lambda:r.list(r.indexinfo),[]);r.opt(105,r.u,v['totalRows']);tables.append(v)
  elif kind==4:
   v=r.prop(100,r.createIndex);v['legacyRoot']=r.opt(101,r.block);entries.append(v)
  else:raise ValueError(kind)
  r.end()
 r.end();assert len(entries)==1;x=entries[0];t=next(t for t in tables if t['name']==table);assert x['table']==table and x['expressions'][0]['names'][-1]==key and x['name']==t['indexes'][0]['name'];c=duckdb.connect(str(loc/a['file']),read_only=True);q=c.execute('select index_name,table_name,is_unique,is_primary,expressions from duckdb_indexes()').fetchall();c.close();assert len(q)==1 and q[0][0]==x['name'] and q[0][1]==x['table'];out.append(dict(profile=a['profile'],lane=table,file=a['file'],sourceSHA=a['sourceSHA'],catalogCount=count,complete=True,consumedBytes=r.i,index=x,external=q[0],key=key))
print(json.dumps(out,separators=(',',':')))
