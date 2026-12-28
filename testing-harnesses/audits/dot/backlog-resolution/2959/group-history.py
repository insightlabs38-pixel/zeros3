import pathlib,sys,tiledb,shutil,json,hashlib,struct
src=pathlib.Path(sys.argv[1]);p=pathlib.Path(sys.argv[2])
cfg={'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2};ctx=tiledb.Ctx(tiledb.Config(cfg))
tiledb.group_create(str(p),ctx=ctx)
shutil.copytree(src/'dense',p/'dense');shutil.copytree(src/'sparse',p/'sparse')
tiledb.group_create(str(p/'nested'),ctx=ctx)
with tiledb.Group(str(p/'nested'),'w',config=tiledb.Config(cfg|{'sm.group.timestamp_end':'1000'}),ctx=ctx) as g:
 g.add(str(p/'sparse'),name='absolute-sparse')
def group(mode,ts,path=p):return tiledb.Group(str(path),mode,config=tiledb.Config(cfg|{'sm.group.timestamp_end':str(ts)}),ctx=ctx)
with group('w',1000) as g:g.add('dense',name='weather-dense',relative=True);g.add('nested',name='nested',relative=True)
with group('w',2000) as g:g.add('sparse',name='weather-sparse',relative=True)
with group('w',3000) as g:g.remove('weather-dense')
with group('w',4000) as g:g.add('dense',name='weather-dense',relative=True)
def members(path,ts):
 with group('r',ts,path) as g:return sorted([dict(name=x.name,uri=x.uri,type=x.type.__name__) for x in g],key=lambda v:v['name'])
def inventory(path):
 return {str(f.relative_to(path)):[f.stat().st_size,hashlib.sha256(f.read_bytes()).hexdigest()] for f in sorted((path/'__group').iterdir()) if f.is_file()}
rows=[]
for t in (999,1000,2000,3000,4000,5000):
 rows.append(dict(ts=t,members=members(p,t)))
 expect={999:[],1000:['nested','weather-dense'],2000:['nested','weather-dense','weather-sparse'],3000:['nested','weather-sparse'],4000:['nested','weather-dense','weather-sparse'],5000:['nested','weather-dense','weather-sparse']}[t]
 assert [x['name'] for x in rows[-1]['members']]==expect
 relocated=pathlib.Path(str(p)+'-relocated')
 if t==5000:
  shutil.copytree(p,relocated)
  old=members(p,t);new=members(relocated,t)
  assert [x['name'] for x in old]==[x['name'] for x in new]
  assert all(str(relocated) in v['uri'] for v in new)
  nestedOld=members(p/'nested',t);nestedNew=members(relocated/'nested',t)
  assert nestedOld==nestedNew
print(json.dumps(dict(rows=rows,physical=inventory(p),nested=inventory(p/'nested'),relocated=members(pathlib.Path(str(p)+'-relocated'),5000),absolute_nested=members(p/'nested',5000)),indent=2))
