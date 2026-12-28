import tiledb,numpy as np,pathlib,shutil,sys,json,hashlib
src=pathlib.Path(sys.argv[1]);p=pathlib.Path(sys.argv[2]);shutil.copytree(src,p)
cfg={'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2};ctx=tiledb.Ctx(tiledb.Config(cfg))
def sha(b):return hashlib.sha256(b).hexdigest()
def read(t):
 with tiledb.open(str(p),'r',timestamp=t,ctx=ctx) as a:
  d=dict(a.meta)
  return {k:(sha(np.array(v,dtype='<i4').tobytes()) if k=='large' else int(v) if isinstance(v,np.integer) else v) for k,v in d.items()}
def files():
 return {f.name:[f.stat().st_size,sha(f.read_bytes())] for f in sorted((p/'__meta').iterdir()) if f.is_file()}
baseline={t:read(t) for t in (4000,5000)};rows=[]
def save(label):
 val={t:read(t) for t in baseline}
 rows.append(dict(step=label,files=files(),values=val,exact={t:val[t]==baseline[t] for t in baseline},markers={f.name:f.read_text().splitlines() for f in (p/'__meta').glob('*.vac')}))
save('original')
tiledb.consolidate(str(p),config=tiledb.Config(cfg|{'sm.consolidation.mode':'array_meta'}),ctx=ctx);save('consolidate')
shutil.copytree(p,str(p)+'-pre-vacuum')
tiledb.vacuum(str(p),config=tiledb.Config(cfg|{'sm.vacuum.mode':'array_meta'}),ctx=ctx);save('vacuum')
assert rows[-1]['exact'][5000]
print(json.dumps(rows,indent=2))
