import pathlib,sys,shutil,json,tiledb,numpy as np,hashlib
src=pathlib.Path(sys.argv[1]);p=pathlib.Path(sys.argv[2]);shutil.copytree(src,p)
cfg={'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2};ctx=tiledb.Ctx(tiledb.Config(cfg))
def sha(b):return hashlib.sha256(b).hexdigest()
for ts in (6000,7000,8000):
 with tiledb.open(str(p),'w',timestamp=ts,ctx=ctx) as a:
  a.meta['shared-station']=f'version-{ts}'
  if ts==6000:a.meta['retire']='initial'
  if ts==7000:del a.meta['retire']
  if ts==8000:a.meta['retire']='new'
def read(t):
 out={}
 with tiledb.open(str(p),'r',timestamp=t,ctx=ctx) as a:
  out['shared-station']=a.meta['shared-station']
  if 'retire' in a.meta:out['retire']=a.meta['retire']
  for ts,name in ():
   if ts>t:continue
   if name!='large':
    for i in (0,511,1023):
     k=f'{name}-key-{i:04d}';out[k]=sha(a.meta[k].encode())
   if name!='small':
    for i in (0,3,5):
     k=f'{name}-map-{i:02d}';out[k]=sha(np.asarray(a.meta[k],dtype='<i2').tobytes())
 return out
baseline={t:read(t) for t in (6000,6500,7000,7500,8000)}
rows=[]
def save(label):
 files={f.name:[f.stat().st_size,sha(f.read_bytes())] for f in sorted((p/'__meta').iterdir()) if f.is_file()}
 v={}
 for t in baseline:
  try:v[t]=read(t)
  except KeyError:v[t]=None
 rows.append(dict(step=label,files=files,exact={t:v[t]==baseline[t] for t in baseline},markers={f.name:f.read_text().splitlines() for f in sorted((p/'__meta').glob('*.vac'))}))
save('original')
for a,b in ((6000,7000),(7000,8000)):
 tiledb.consolidate(str(p),config=tiledb.Config(cfg|{'sm.consolidation.mode':'array_meta','sm.consolidation.timestamp_start':str(a),'sm.consolidation.timestamp_end':str(b)}),ctx=ctx)
 save(f'consolidate-{a}-{b}')
shutil.copytree(p,str(p)+'-pre-vacuum')
tiledb.vacuum(str(p),config=tiledb.Config(cfg|{'sm.vacuum.mode':'array_meta'}),ctx=ctx)
save('vacuum')
print(json.dumps(rows,indent=2))
