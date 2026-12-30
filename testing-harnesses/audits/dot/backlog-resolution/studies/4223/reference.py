import hashlib,json,pathlib,random,struct,sys
import numpy as np
root,derived=map(pathlib.Path,sys.argv[1:3])
a=json.loads(pathlib.Path('studies/4215/out/result.json').read_text())['rows'];d=json.loads(pathlib.Path('studies/4216/out/physical.json').read_text())
out=[]
def sha(b):return hashlib.sha256(b).hexdigest()
for folder,rows in [(root,a),(derived,d)]:
 for f in rows:
  if 'physical' not in f or f['physical']['compressed']:continue
  q=f['physical'];b=(folder/f['file']).read_bytes();assert sha(b)==f['sourceSHA'];n=q['points'];w=q['pointSize'];off=q['pointOffset']
  xyz=np.ndarray((n,3),dtype='<i4',buffer=b,offset=off,strides=(w,4)) if n else np.zeros((0,3),dtype='<i4')
  rng=random.Random(4223)
  if n:mn=xyz.min(axis=0).astype(np.int64);mx=xyz.max(axis=0).astype(np.int64)
  else:mn=mx=np.zeros(3,dtype=np.int64)
  groups={}
  for width in (128,1024,4096):
   groups[width]=[(i,min(i+width,n),xyz[i:i+width].min(axis=0),xyz[i:i+width].max(axis=0)) for i in range(0,n,width)]
  qrows=[]
  boxes=[('full',mn,mx)]
  if n:
   for i in range(8):
    start=np.array([rng.random()*.85 for _ in range(3)]);end=start+.15
    if i%2==0:start[2]=0;end[2]=1
    lo=np.floor(mn+(mx-mn)*start).astype(np.int64);hi=np.ceil(mn+(mx-mn)*end).astype(np.int64);boxes.append(('extent',lo,hi))
   for i in range(4):
    center=xyz[rng.randrange(n)].astype(np.int64);delta=np.maximum(1,(mx-mn)//100);lo=np.maximum(mn,center-delta);hi=np.minimum(mx,center+delta);boxes.append(('point-neighborhood',lo,hi))
   # Exact duplicate-coordinate selection and negative outside where int32 permits.
   center=xyz[rng.randrange(n)].astype(np.int64);boxes.append(('single-coordinate',center,center))
   if mx[0]<2147483647:
    lo=mn.copy();hi=mx.copy();lo[0]=hi[0]=mx[0]+1;boxes.append(('outside',lo,hi))
  else:boxes.append(('empty',mn,mx))
  for mode,lo,hi in boxes:
   mask=np.all((xyz>=lo)&(xyz<=hi),axis=1);ids=np.flatnonzero(mask)
   digest=hashlib.sha256()
   for i in ids:
    k=int(i);digest.update(struct.pack('<Q',k));digest.update(b[off+k*w:off+(k+1)*w])
   arms=[]
   for width,gg in groups.items():
    selected=[(i,j) for i,j,a,z in gg if np.all((a<=hi)&(z>=lo))]
    assert sum(int(mask[i:j].sum()) for i,j in selected)==len(ids)
    arms.append(dict(rowsPerGroup=width,groups=len(gg),selectedGroups=len(selected),candidateRows=sum(j-i for i,j in selected),candidateBytes=w*sum(j-i for i,j in selected),rawBoundsBytes=len(gg)*24))
   qrows.append(dict(mode=mode,min=lo.tolist(),max=hi.tolist(),outputRows=len(ids),outputBytes=len(ids)*w,first=int(ids[0]) if len(ids) else None,last=int(ids[-1]) if len(ids) else None,ordinalRowSHA=digest.hexdigest(),arms=arms))
  out.append(dict(file=f['file'],derived=folder==derived,sourceSHA=f['sourceSHA'],size=len(b),rows=n,width=w,queries=qrows))
print(json.dumps(out,separators=(',',':')))
