import hashlib,json,pathlib,shutil,struct,sys,tiledb
src=pathlib.Path(sys.argv[1]);p=pathlib.Path(sys.argv[2]);shutil.copytree(src,p)
cfg={'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2};ctx=tiledb.Ctx(tiledb.Config(cfg))
def sha(b):return hashlib.sha256(b).hexdigest()
def read(t):
 with tiledb.open(str(p),'r',timestamp=t,ctx=ctx) as a:d=a[:]
 return {(int(x),int(y)):int(v) for x,y,v in zip(d['x'],d['y'],d['v'])}
def digest(d):return sha(json.dumps(sorted(d.items())).encode())
before={t:read(t) for t in (1000,2000,3000,4000)}
cut=sorted(before[4000].values())[len(before[4000])//2]
with tiledb.open(str(p),'d',timestamp=4000,ctx=ctx) as a:a.query(cond=f'v > {cut}').submit()
after={t:read(t) for t in before};assert all(after[t]==before[t] for t in (1000,2000,3000))
assert after[4000]=={k:v for k,v in before[4000].items() if v<=cut}
markers=p/'__commits';payloads={x.name:x.read_bytes() for x in markers.glob('*.del')};assert len(payloads)==1
tiledb.consolidate(str(p),config=tiledb.Config(cfg|{'sm.consolidation.mode':'commits'}),ctx=ctx)
entries=[]
for f in sorted(markers.glob('*.con')):
 b=f.read_bytes();pos=0
 while pos<len(b):
  end=b.index(b'\n',pos);name=b[pos:end].decode();pos=end+1
  if name.endswith(('.del','.upd')):
   n=struct.unpack_from('<Q',b,pos)[0];pos+=8;v=b[pos:pos+n];pos+=n
   assert len(v)==n and v==payloads[pathlib.Path(name).name]
   entries.append(dict(name=name,bytes=n,sha=sha(v)))
  else:
   assert name.endswith('.wrt');entries.append(dict(name=name,bytes=0))
 assert pos==len(b)
tiledb.vacuum(str(p),config=tiledb.Config(cfg|{'sm.vacuum.mode':'commits'}),ctx=ctx)
assert all(read(t)==after[t] for t in after)
print(json.dumps(dict(cut=cut,before={t:[len(v),digest(v)] for t,v in before.items()},after={t:[len(v),digest(v)] for t,v in after.items()},entries=entries,remaining=sorted(x.name for x in markers.iterdir())),indent=2))
