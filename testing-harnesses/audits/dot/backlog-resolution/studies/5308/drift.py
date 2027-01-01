import gzip,hashlib,json,pathlib,struct,time
import numpy as np,netCDF4 as nc
from scipy.stats import wasserstein_distance
out=pathlib.Path(__file__).parent/'out';root=pathlib.Path('/tmp/zs-fashion5308')
def sha(a):return hashlib.sha256(np.ascontiguousarray(a).tobytes()).hexdigest()
def fashion():
 b=gzip.decompress((root/'t10k-images-idx3-ubyte.gz').read_bytes());magic,n,h,w=struct.unpack('>4I',b[:16]);assert magic==2051 and n==10000 and h*w==784
 a=np.frombuffer(b[16:],np.uint8).reshape(n,h*w).astype(np.float32)/255
 b=gzip.decompress((root/'t10k-labels-idx1-ubyte.gz').read_bytes());magic,k=struct.unpack('>2I',b[:8]);assert magic==2049 and k==n
 labels=np.frombuffer(b[8:],np.uint8);g=[np.flatnonzero(labels==i) for i in range(10)]
 aidx=np.concatenate([x[:250] for x in g]);bidx=np.concatenate([x[250:500] for x in g])
 # Shifted cohorts drawn only from the remaining rows, not transformed copies.
 cidx=np.concatenate([x[500:900] if i in (0,2,4,6) else x[500:650] for i,x in enumerate(g)])
 didx=np.concatenate([g[i][650:1000] for i in (5,7,9)])
 return {'base':a[aidx],'stable':a[bidx],'mild':a[cidx],'shift':a[didx]}
def weather():
 p=pathlib.Path('/tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc')
 with nc.Dataset(p) as d:
  d.set_auto_maskandscale(False);x=np.asarray(d.variables['air'][:],dtype=np.float32).reshape(len(d.dimensions['time']),-1)
  t=d.variables['time'];dates=nc.num2date(t[:],t.units,calendar=getattr(t,'calendar','standard'))
 groups={'base':np.array([i for i,d in enumerate(dates) if d.year==2013 and d.month in (1,2,12)]),'stable':np.array([i for i,d in enumerate(dates) if d.year==2014 and d.month in (1,2,12)]),'mild':np.array([i for i,d in enumerate(dates) if d.year==2014 and d.month in (3,4,11)]),'shift':np.array([i for i,d in enumerate(dates) if d.year==2014 and d.month in (6,7,8)])}
 a=x[groups['base']];mu=float(a.mean());sig=float(a.std());return {k:(x[v]-mu)/sig for k,v in groups.items()}
def assign(x,c):
 # stable deterministic ties with first centre, block bounded.
 out=[]
 for i in range(0,len(x),512):
  q=x[i:i+512];ds=np.sum(q*q,axis=1)[:,None]+np.sum(c*c,axis=1)[None,:]-2*q@c.T
  out.append(np.argmin(ds,axis=1))
 return np.concatenate(out)
def book(x,k,proj,seed):
 rng=np.random.default_rng(seed);c=x[rng.choice(len(x),min(k,len(x)),replace=False)].copy()
 for _ in range(12):
  ids=assign(x,c);counts=np.bincount(ids,minlength=len(c));s=np.zeros_like(c,dtype=np.float64);np.add.at(s,ids,x)
  for j in range(len(c)):
   if counts[j]:c[j]=s[j]/counts[j]
 ids=assign(x,c);w=np.bincount(ids,minlength=len(c)).astype(np.int64);keep=w>0
 # Compute per-projection residual on actual vectors and exact codebook assignment.
 res=np.mean(np.abs((x-c[ids]).astype(np.float64)@proj),axis=0)
 return c[keep],w[keep],res
def sw(a,b,wa=None,wb=None):
 return float(np.mean([wasserstein_distance(a[:,i],b[:,i],u_weights=wa,v_weights=wb) for i in range(a.shape[1])]))
def profile(name,data):
 dim=data['base'].shape[1];rng=np.random.default_rng(5308);proj=rng.normal(size=(dim,32));proj/=np.linalg.norm(proj,axis=0)
 actual={k:x.astype(np.float64)@proj for k,x in data.items()}
 rows=[];books={}
 for k in (16,64,128):
  for label,x in data.items():
   start=time.perf_counter();c,w,res=book(x,k,proj,5308+k);books[(k,label)]=(c,w,res);duration=time.perf_counter()-start
   rows.append({'kind':'book','family':name,'group':label,'k':k,'rows':len(x),'dim':dim,'centres':len(c),'bytes':int(c.nbytes+w.nbytes+res.nbytes),'raw_bytes':int(x.nbytes),'summary_sha':sha(c)+':'+sha(w)+':'+sha(res),'build_seconds':duration,'mean_projected_residual':float(res.mean())})
  c,w,err=books[(k,'base')];ap=c.astype(np.float64)@proj
  for label in ('stable','mild','shift'):
   other,weights,oe=books[(k,label)];bp=other.astype(np.float64)@proj
   exact=sw(actual['base'],actual[label]);weighted=sw(ap,bp,w,weights);unweighted=sw(ap,bp)
   bound=float(err.mean()+oe.mean());assert abs(exact-weighted)<=bound+1e-10
   # Shared-book occupancy is a distinct summary with comparable cell identities.
   ax=np.bincount(assign(data['base'],c),minlength=len(c));bx=np.bincount(assign(data[label],c),minlength=len(c))
   l1=float(np.abs(ax/ax.sum()-bx/bx.sum()).sum())
   rows.append({'kind':'comparison','family':name,'group':label,'k':k,'exact_sw1':exact,'weighted_sw1':weighted,'unweighted_sw1':unweighted,'bracket':[max(0,weighted-bound),weighted+bound],'bound':bound,'occupancy_l1':l1})
  vals=[r for r in rows if r['kind']=='comparison' and r['k']==k]
  print(name,k,[(r['group'],round(r['exact_sw1'],5),round(r['weighted_sw1'],5),round(r['bound'],5)) for r in vals],flush=True)
 # Persist exact codebook vectors/counts for a separate portable replayer.
 np.savez_compressed(out/(name+'-codebooks.npz'),projections=proj,**{f'{k}_{label}_{field}':value for (k,label),(c,w,e) in books.items() for field,value in [('centres',c),('weights',w),('error',e)]})
 return rows,{'family':name,'projections_sha':sha(proj),'cohorts':{k:{'rows':len(x),'sha256':sha(x)} for k,x in data.items()}}
rows=[];manifest=[]
for name,fn in [('fashion',fashion),('weather',weather)]:
 r,m=profile(name,fn());rows+=r;manifest.append(m)
(out/'drift.json').write_text(json.dumps({'data':manifest,'results':rows},indent=2)+'\n')
