import pathlib,sys,tiledb,hashlib,json
root=pathlib.Path(sys.argv[1]);before=json.load(open(sys.argv[2]));source=json.load(open(sys.argv[3]))
cfg={'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2};ctx=tiledb.Ctx(tiledb.Config(cfg))
out=[]
for ts in (2000,4000):
 p=root/str(ts)
 with tiledb.Group(str(p),'r',config=tiledb.Config(cfg|{'sm.group.timestamp_end':str(ts)}),ctx=ctx) as g:
  members=sorted([(x.name,x.uri,x.type.__name__) for x in g],key=lambda x:x[0])
 expect=next(x['members'] for x in before['rows'] if x['ts']==ts)
 assert [(a,c) for a,b,c in members]==[(x['name'],x['type']) for x in expect] and all(str(p) in b for a,b,c in members)
 # Absolute nested URI must remain opaque original; never open it.
 with tiledb.Group(str(p/'nested'),'r',config=tiledb.Config(cfg|{'sm.group.timestamp_end':str(ts)}),ctx=ctx) as g:
  actual=[dict(name=x.name,uri=x.uri,type=x.type.__name__) for x in g]
  assert actual==before['absolute_nested']
 digests={}
 for kind in ('dense','sparse'):
  readts=min(ts,3000)
  with tiledb.open(str(p/kind),'r',timestamp=readts,ctx=ctx) as a:d=a[:]
  if kind=='dense':h=hashlib.sha256(d['v'].tobytes()).hexdigest()
  else:h=hashlib.sha256(json.dumps(sorted({(int(x),int(y)):int(v) for x,y,v in zip(d['x'],d['y'],d['v'])}.items())).encode()).hexdigest()
  expected=next(x for x in source[kind] if x['timestamp']==readts)
  assert h==expected['array_sha' if kind=='dense' else 'sha']
  digests[kind]=h
 out.append(dict(ts=ts,members=members,absolute_nested=actual,arrays=digests))
print(json.dumps(out,indent=2))
