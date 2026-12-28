import hashlib,json,pathlib,shutil,sys
import numpy as np,tiledb
src=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);dest.mkdir(parents=True,exist_ok=True)
cfg0={'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}
ctx=tiledb.Ctx(tiledb.Config(cfg0))
def sha(b):return hashlib.sha256(b).hexdigest()
def inventory(p):
 return {str(x.relative_to(p)):(x.stat().st_size,sha(x.read_bytes())) for x in sorted(p.rglob('*')) if x.is_file()}
def delta(a,b):
 return dict(added={p:b[p] for p in sorted(b.keys()-a.keys())},removed={p:a[p] for p in sorted(a.keys()-b.keys())},changed={p:[a[p],b[p]] for p in sorted(a.keys()&b.keys()) if a[p]!=b[p]})
def read(p,kind,t):
 with tiledb.open(str(p),'r',timestamp=t,ctx=ctx) as a:d=a[:]
 if kind=='dense':return sha(d['v'].tobytes())
 vals={(int(x),int(y)):int(v) for x,y,v in zip(d['x'],d['y'],d['v'])}
 return sha(json.dumps(sorted(vals.items())).encode())
def marker_text(p):
 out={}
 for f in sorted((p/'__commits').iterdir()):
  if f.is_file() and f.suffix in ('.con','.vac','.ign'):
   b=f.read_bytes()
   try:out[f.name]=b.decode('utf-8').splitlines()
   except UnicodeDecodeError:out[f.name]=dict(bytes=len(b),sha=sha(b))
 return out
out={}
for kind in ('dense','sparse'):
 p=dest/kind
 if p.exists():raise SystemExit('preserve old lifecycle output')
 shutil.copytree(src/kind,p)
 initial=inventory(p);baseline={t:read(p,kind,t) for t in (1000,2000,3000)}
 rows=[];old=initial
 def save(label):
  global old
  new=inventory(p);d={t:read(p,kind,t) for t in baseline};assert d[3000]==baseline[3000]
  rows.append(dict(step=label,delta=delta(old,new),files=len(new),bytes=sum(x[0] for x in new.values()),views=d,exact={t:d[t]==baseline[t] for t in baseline},markers=marker_text(p)))
  old=new
 save('original')
 tiledb.consolidate(str(p),config=tiledb.Config(cfg0|{'sm.consolidation.mode':'commits'}),ctx=ctx);save('commit-consolidation')
 tiledb.vacuum(str(p),config=tiledb.Config(cfg0|{'sm.vacuum.mode':'commits'}),ctx=ctx);save('commit-vacuum')
 tiledb.consolidate(str(p),config=tiledb.Config(cfg0|{'sm.consolidation.mode':'fragments','sm.consolidation.steps':1,'sm.consolidation.step_min_frags':2,'sm.consolidation.step_max_frags':3,'sm.consolidation.amplification':100.0,'sm.consolidation.buffer_size':1<<20}),ctx=ctx);save('data-consolidation')
 # Keep exact pre-vacuum copy as historical external fixture.
 shutil.copytree(p,dest/(kind+'-pre-vacuum'))
 tiledb.vacuum(str(p),config=tiledb.Config(cfg0|{'sm.vacuum.mode':'fragments'}),ctx=ctx);save('data-vacuum')
 out[kind]=dict(baseline=baseline,rows=rows)
print(json.dumps(out,indent=2))
