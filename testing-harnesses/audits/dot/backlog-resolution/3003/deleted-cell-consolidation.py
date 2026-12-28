import pathlib,sys,tiledb,numpy as np,shutil,json,hashlib
src=pathlib.Path(sys.argv[1]);p=pathlib.Path(sys.argv[2]);shutil.copytree(src,p)
cfg={'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2};ctx=tiledb.Ctx(tiledb.Config(cfg))
def sha(b):return hashlib.sha256(b).hexdigest()
def read(t):
 with tiledb.open(str(p),'r',timestamp=t,ctx=ctx) as a:d=a[:]
 return {(int(x),int(y)):int(v) for x,y,v in zip(d['x'],d['y'],d['v'])}
pre=read(3000);deleted=read(4000);keys=sorted(set(pre)-set(deleted))[:100]
assert len(keys)==100
with tiledb.open(str(p),'w',timestamp=5000,ctx=ctx) as a:
 a[np.array([x for x,y in keys],dtype=np.int32),np.array([y for x,y in keys],dtype=np.int32)]={'v':np.full(len(keys),31000,dtype=np.int16)}
latest=read(5000);assert all(latest[k]==31000 for k in keys)
times=(999,1000,1500,2000,2500,3000,3500,4000,4500,5000)
baseline={t:read(t) for t in times};rows=[]
def save(label):
 files={str(f.relative_to(p)):[f.stat().st_size,sha(f.read_bytes())] for f in p.rglob('*') if f.is_file()}
 vals={t:read(t) for t in times};rows.append(dict(step=label,files=files,views={t:[len(v),sha(json.dumps(sorted(v.items())).encode())] for t,v in vals.items()},exact={t:vals[t]==baseline[t] for t in times}))
save('original')
c=tiledb.Config(cfg|{'sm.consolidation.mode':'fragments','sm.consolidation.steps':'1','sm.consolidation.step_min_frags':'2','sm.consolidation.step_max_frags':'4','sm.consolidation.amplification':'100.0','sm.consolidation.buffer_size':str(1<<20),'sm.consolidation.purge_deleted_cells':'false'})
tiledb.consolidate(str(p),config=c,ctx=ctx);save('consolidation')
shutil.copytree(p,str(p)+'-pre-vacuum')
tiledb.vacuum(str(p),config=tiledb.Config(cfg|{'sm.vacuum.mode':'fragments'}),ctx=ctx);save('vacuum')
print(json.dumps(dict(reinserted=len(keys),rows=rows),indent=2))
