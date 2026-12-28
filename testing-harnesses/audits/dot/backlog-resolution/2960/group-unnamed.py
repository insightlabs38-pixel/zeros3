import pathlib,sys,shutil,tiledb,json,hashlib
src=pathlib.Path(sys.argv[1]);p=pathlib.Path(sys.argv[2]);shutil.copytree(src,p)
cfg={'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2};ctx=tiledb.Ctx(tiledb.Config(cfg))
shutil.copytree(p/'dense',p/'extra')
def group(mode,ts):return tiledb.Group(str(p),mode,config=tiledb.Config(cfg|{'sm.group.timestamp_end':str(ts)}),ctx=ctx)
with group('w',6000) as g:g.add('extra',relative=True)
with group('w',7000) as g:g.remove('extra')
rows=[]
for t in (5000,6000,7000):
 with group('r',t) as g:
  members=sorted([dict(name=x.name,uri=x.uri,type=x.type.__name__) for x in g],key=lambda v:v['name'] or v['uri'])
  rows.append(dict(ts=t,members=members))
  assert any(x['name'] is None for x in members)==(t==6000)
print(json.dumps(dict(rows=rows,physical={f.name:[f.stat().st_size,hashlib.sha256(f.read_bytes()).hexdigest()] for f in (p/'__group').iterdir()}),indent=2))
