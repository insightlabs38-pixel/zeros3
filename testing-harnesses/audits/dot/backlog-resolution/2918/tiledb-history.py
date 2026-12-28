import hashlib,json,pathlib,shutil,sys
import numpy as np,tiledb
src=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);dest.mkdir(parents=True,exist_ok=True)
assert hashlib.sha256(src.read_bytes()).hexdigest()=='f21df9e1f62f2dd855f6015bd0ddcf7fe23b6f1895d5ecc94dfb8bed272203f1'
a=np.load(src).reshape(835,128);assert a.dtype==np.int16
config=tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2})
ctx=tiledb.Ctx(config)
def sha(b):return hashlib.sha256(b).hexdigest()
def inventory(p):
 return {str(x.relative_to(p)):(x.stat().st_size,sha(x.read_bytes())) for x in sorted(p.rglob('*')) if x.is_file()}
def diff(old,new):
 return dict(added=len(new.keys()-old.keys()),removed=len(old.keys()-new.keys()),changed=sum(new[k]!=old[k] for k in new.keys()&old.keys()),bytes_added=sum(new[k][0] for k in new.keys()-old.keys()),bytes_removed=sum(old[k][0] for k in old.keys()-new.keys()))
def dense_read(uri,ts):
 with tiledb.open(str(uri),'r',timestamp=ts,ctx=ctx) as arr:return arr[:]['v']
def sparse_read(uri,ts):
 with tiledb.open(str(uri),'r',timestamp=ts,ctx=ctx) as arr:
  d=arr[:];return {(int(x),int(y)):int(v) for x,y,v in zip(d['x'],d['y'],d['v'])}
def closure_report(x):
 return dict(files=len(x),logical_bytes=sum(v[0] for v in x.values()),fragments=sorted({p.split('/')[1] for p in x if p.startswith('__fragments/') and '/' in p}),commits=sorted(p for p in x if p.startswith('__commits/')))
filters=tiledb.FilterList([tiledb.ZstdFilter(level=3)],ctx=ctx)
dim=tiledb.Domain(tiledb.Dim(name='x',domain=(0,834),tile=64,dtype=np.int32,ctx=ctx),tiledb.Dim(name='y',domain=(0,127),tile=32,dtype=np.int32,ctx=ctx),ctx=ctx)
dense=dest/'dense';sparse=dest/'sparse'
for uri,sp in ((dense,False),(sparse,True)):
 if uri.exists():raise SystemExit('output exists; preserve old experiment')
 schema=tiledb.ArraySchema(domain=dim,attrs=[tiledb.Attr(name='v',dtype=np.int16,filters=filters,ctx=ctx)],sparse=sp,cell_order='row-major',tile_order='row-major',capacity=512,allows_duplicates=False,ctx=ctx)
 tiledb.Array.create(str(uri),schema)
out={'version':tiledb.__version__,'core':tiledb.libtiledb.version(),'source_sha':sha(src.read_bytes()),'dense':[],'sparse':[]}
old=inventory(dense);states={}
v=a.copy()
with tiledb.open(str(dense),'w',timestamp=1000,ctx=ctx) as arr:arr[:]=v
states[1000]=v.copy()
for ts,lo,hi,rs in [(1000,0,835,0),(2000,64,128,320),(3000,300,396,600)]:
 if ts!=1000:
  v[lo:hi,:]=a[rs:rs+(hi-lo),:]
  with tiledb.open(str(dense),'w',timestamp=ts,ctx=ctx) as arr:arr[lo:hi,:]=v[lo:hi,:]
  states[ts]=v.copy()
 now=inventory(dense);assert all(dense_read(dense,t).tobytes()==q.tobytes() for t,q in states.items())
 out['dense'].append(dict(timestamp=ts,inventory=closure_report(now),delta=diff(old,now),array_sha=sha(v.tobytes())))
 old=now
# Sparse observed data-derived coordinates, exact overwrites of prior positions.
old=inventory(sparse);states_s={};values={}
for ts,mask,shift in [(1000,np.abs(a.astype(np.int32))%17==0,0),(2000,np.abs(a.astype(np.int32))%19==0,71),(3000,np.abs(a.astype(np.int32))%23==0,157)]:
 x,y=np.where(mask);z=a[(x+shift)%a.shape[0],y]
 with tiledb.open(str(sparse),'w',timestamp=ts,ctx=ctx) as arr:arr[x.astype(np.int32),y.astype(np.int32)]={'v':z}
 values.update({(int(i),int(j)):int(k) for i,j,k in zip(x,y,z)});states_s[ts]=values.copy()
 now=inventory(sparse);assert all(sparse_read(sparse,t)==q for t,q in states_s.items())
 out['sparse'].append(dict(timestamp=ts,inventory=closure_report(now),delta=diff(old,now),cells=len(values),sha=sha(json.dumps(sorted(values.items())).encode())))
 old=now
# Actual commit boundary: isolated clone of final dense generation; remove only
# the new writer's commit marker and compare visible logical history.
clone=dest/'dense-commit-control';shutil.copytree(dense,clone)
last=sorted(p for p in (clone/'__commits').glob('__3000_3000*') if p.is_file())
assert len(last)==1,last
q=last[0];saved=q.read_bytes();q.unlink()
assert dense_read(clone,3000).tobytes()==states[2000].tobytes()
q.write_bytes(saved);assert dense_read(clone,3000).tobytes()==states[3000].tobytes()
out['commit_control']=dict(removed=q.name,marker_bytes=len(saved),before=sha(states[2000].tobytes()),after=sha(states[3000].tobytes()))
# Consolidate fragment metadata on copies only, then confirm historical views.
for name,uri,states0,reader in [('dense',dense,states,dense_read),('sparse',sparse,states_s,sparse_read)]:
 cp=dest/(name+'-consolidated');shutil.copytree(uri,cp);prev=inventory(cp)
 cfg=tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2,'sm.consolidation.mode':'fragment_meta'})
 tiledb.consolidate(str(cp),config=cfg,ctx=ctx)
 current=inventory(cp)
 for t,q in states0.items():
  got=reader(cp,t)
  assert (got.tobytes()==q.tobytes() if name=='dense' else got==q)
 out[name+'_meta_consolidation']=dict(delta=diff(prev,current),inventory=closure_report(current))
print(json.dumps(out,indent=2))
