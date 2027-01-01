from pathlib import Path
import json,sys,hashlib,random
import numpy as np,nibabel as nib
from nibabel.cifti2 import cifti2_axes as ax
def sha(b):return hashlib.sha256(b).hexdigest()
def canon(a):
 a=np.ascontiguousarray(a);return a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes()
def options(a):
 n=len(a);v=[dict(kind='all'),dict(kind='indices',indices=list(range(0,n,3)))]
 if isinstance(a,ax.BrainModelAxis):
  names=list(dict.fromkeys(a.name.tolist()))
  for name in names:
   v.append(dict(kind='structure',name=name))
   ids=np.nonzero((a.name==name)&(a.vertex>=0))[0]
   if len(ids):v.append(dict(kind='surface',name=name,vertices=a.vertex[ids[::2]].tolist()))
   ids=np.nonzero((a.name==name)&np.all(a.voxel>=0,axis=1))[0]
   if len(ids):
    lo=np.min(a.voxel[ids],axis=0);hi=np.max(a.voxel[ids],axis=0)+1;hi[0]=max(lo[0]+1,(lo[0]+hi[0])//2);v.append(dict(kind='voxel-box',name=name,lo=lo.tolist(),hi=hi.tolist()))
 elif isinstance(a,(ax.ScalarAxis,ax.LabelAxis,ax.ParcelsAxis)):
  for name in a.name.tolist():v.append(dict(kind='name',name=name))
 elif isinstance(a,ax.SeriesAxis):
  v.append(dict(kind='series',lo=float(a.start+a.step*(n//4)),hi=float(a.start+a.step*max(n//4+1,3*n//4))))
 return v
def choose(a,s):
 k=s['kind'];n=len(a)
 if k=='all':return list(range(n))
 if k=='indices':return s['indices']
 if k in ('name','structure'):return [i for i,x in enumerate(a.name)if x==s['name']]
 if k=='surface':return [i for i,x in enumerate(a.name)if x==s['name']and int(a.vertex[i])in s['vertices']]
 if k=='voxel-box':return [i for i,x in enumerate(a.name)if x==s['name']and all(l<=v<h for l,v,h in zip(s['lo'],a.voxel[i],s['hi']))]
 if k=='series':return [i for i in range(n)if s['lo']<=a.start+a.step*i<s['hi']]
 raise ValueError(k)
def main():
 rows=[]
 for study,path in [(5269,'/tmp/zs-cifti5269-restored'),(5271,'/tmp/zs-cifti5271-restored')]:
  for p in sorted(Path(path).iterdir()):
   im=nib.load(p);a=im.dataobj.get_unscaled();axes=[im.header.get_axis(i)for i in range(len(im.shape))];opts=[options(x)for x in axes];rng=random.Random(5274);qs=[]
   for k in range(32):
    sel=[o[(k+j)%len(o)]if k<12 else rng.choice(o)for j,o in enumerate(opts)];ids=[choose(axis,s)for axis,s in zip(axes,sel)];idx=np.ix_(*[np.array(x,dtype=np.int64)for x in ids]);raw=a[idx]
    qs.append(dict(selectors=sel,positions=ids,shape=list(raw.shape),raw_sha=sha(canon(raw))))
   rows.append(dict(study=study,label=p.name,shape=list(a.shape),itemsize=a.dtype.itemsize,queries=qs))
 print(json.dumps(rows,indent=2,sort_keys=True))
if __name__=='__main__':main()
