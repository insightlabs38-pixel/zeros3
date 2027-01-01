import pathlib,hashlib,json,math,numpy as np
from scipy.stats import wasserstein_distance
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5311/out';root=pathlib.Path('/tmp/zs-vector-dist5311');root.mkdir(exist_ok=True)
ns={'__file__':str(base/'5308/drift.py')}
exec(compile((base/'5308/drift.py').read_text().split('rows=[];manifest=[]',1)[0],str(base/'5308/drift.py'),'exec'),ns)
MASK=(1<<64)-1;SEED=5311;DIRS=32;BINS=128
def mix(x):
 z=(x+0x9e3779b97f4a7c15)&MASK
 z=((z^(z>>30))*0xbf58476d1ce4e5b9)&MASK
 z=((z^(z>>27))*0x94d049bb133111eb)&MASK
 return z^(z>>31)
def projection(x):
 n,d=x.shape;sign=np.asarray([[1 if mix((SEED+j*d+i)&MASK)>>63 else -1 for i in range(d)] for j in range(DIRS)],dtype=np.int8)
 y=np.zeros((n,DIRS),dtype=np.float64)
 # Explicit sequential float64 accumulation; identical ordered operations in Go.
 for i in range(d):y+=x[:,i,None].astype(np.float64)*sign[:,i]
 y*=1/math.sqrt(d)
 return y,sign
def hist(y):
 lo=y.min(axis=0);hi=y.max(axis=0);width=np.where(hi>lo,(hi-lo)/BINS,1)
 mid=lo[None,:]+(np.arange(BINS)[:,None]+.5)*width[None,:];mid[:,lo==hi]=lo[lo==hi]
 index=np.minimum(BINS-1,np.maximum(0,np.floor((y-lo)/width).astype(np.int64)))
 counts=np.stack([np.bincount(index[:,j],minlength=BINS) for j in range(DIRS)],axis=1)
 err=np.abs(y-mid[index,np.arange(DIRS)[None,:]]).mean(axis=0)
 return lo,hi,counts,err,mid
def sw(a,b,aw=None,bw=None):return float(np.mean([wasserstein_distance(a[:,j],b[:,j],u_weights=None if aw is None else aw[:,j],v_weights=None if bw is None else bw[:,j]) for j in range(DIRS)]))
rows=[];comps=[]
for family,fn in [('fashion',ns['fashion']),('weather',ns['weather'])]:
 ds=fn();receipts={};actual={}
 for label,x in ds.items():
  # Actual deterministic disjoint holdout of each larger cohort, including
  # weather seasonal data. Use all rows if fewer than the requested bound.
  n=min(len(x),512 if family=='fashion' else 192)
  a=x[np.linspace(0,len(x)-1,n,dtype=int)].astype('<f4')
  path=root/(family+'-'+label+'.f32');path.write_bytes(a.tobytes())
  y,s=projection(a);lo,hi,counts,err,mid=hist(y)
  rows.append({'family':family,'label':label,'name':path.name,'rows':len(a),'dim':a.shape[1],'sha256':hashlib.sha256(path.read_bytes()).hexdigest(),'sign_sha256':hashlib.sha256(s.tobytes()).hexdigest(),'lo':lo.tolist(),'hi':hi.tolist(),'counts':counts.T.tolist(),'error':err.tolist()})
  actual[label]=y;receipts[label]=(mid,counts,err)
 for label in ('stable','mild','shift'):
  a,aw,ae=receipts['base'];b,bw,be=receipts[label];ex=sw(actual['base'],actual[label]);est=sw(a,b,aw,bw);bound=float((ae+be).mean());assert abs(ex-est)<=bound+1e-12
  comps.append({'family':family,'label':label,'exact':ex,'estimate':est,'bound':bound})
(out/'oracle.json').write_text(json.dumps({'seed':SEED,'directions':DIRS,'bins':BINS,'fixtures':rows,'comparisons':comps},indent=2)+'\n')
for r in comps:print(r)
