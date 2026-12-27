"""Actual scientific data reference, independent ordered gather from shared union.
No upstream fixture execution or rehosting. Synthetic selection order controls
on real producer arrays are explicitly distinguished from recorded requests."""
from pathlib import Path
import gzip,pickletools,hashlib,json,random,statistics
import numpy as np
root=Path(__file__).parent
src=root.parent/'2326'
manifest=json.loads((src/'manifest.json').read_text())
p=src/'external/tests/data/snapshot/eagle_snap_data.dat.gz'
r=next(x for x in manifest['files'] if x['path']=='tests/data/snapshot/eagle_snap_data.dat.gz')
assert hashlib.sha256(p.read_bytes()).hexdigest()==r['sha256']
raw={};field=None
for op,a,_ in pickletools.genops(gzip.decompress(p.read_bytes())):
 if op.name=='SHORT_BINUNICODE' and a in ('ptype1_pos','ptype1_vel'):field=a
 elif op.name=='BINBYTES' and field:raw[field]=a;field=None
arrs={'Coordinates':np.frombuffer(raw['ptype1_pos'],dtype='<f8').reshape(1000,3),'Velocity':np.frombuffer(raw['ptype1_vel'],dtype='<f4').reshape(1000,3)}
rows=json.loads((src/'results.json').read_text())['rows']
def union(spans):
 out=[]
 for lo,hi in sorted(spans):
  if lo<0 or hi<lo or hi>1000:raise ValueError('selection outside original array')
  if lo==hi:continue
  if out and lo<=out[-1][1]:out[-1]=(out[-1][0],max(out[-1][1],hi))
  else:out.append((lo,hi))
 return out
def exact(arr,spans,col,ncol,chunk):
 assert 0<=col<=3 and 0<=ncol<=3-col
 # Oracle explicitly retains caller order and duplicates.
 want=b''.join(arr[lo:hi,col:col+ncol].tobytes() for lo,hi in spans)
 runs=union(spans)
 # Native-style logical read units, not physical I/O. Use independent
 # exact source chunk extraction, then caller-order scatter/gather.
 def hit(lo,hi):
  return list(range(lo//chunk,(hi-1)//chunk+1)) if hi>lo else []
 before=[x for lo,hi in spans for x in hit(lo,hi)]
 after=sorted({x for lo,hi in runs for x in hit(lo,hi)})
 storage={i:arr[i*chunk:min((i+1)*chunk,len(arr)),col:col+ncol] for i in after}
 parts=[]
 for lo,hi in spans:
  for i in hit(lo,hi):
   a=max(lo,i*chunk)-i*chunk;b=min(hi,(i+1)*chunk)-i*chunk
   parts.append(storage[i][a:b].tobytes())
 got=b''.join(parts);assert got==want
 return dict(before_cells=len(before),after_cells=len(after),caller_runs=len(spans),union_runs=len(runs),returned=len(got),row_sha=hashlib.sha256(got).hexdigest(),
             before_full_grid_upper=len(before)*chunk*3*arr.dtype.itemsize,after_full_grid_upper=len(after)*chunk*3*arr.dtype.itemsize)
results=[]
for r in rows:
 a,b=r['slice'];spans=[(x,x+n) for x,n in zip(*a)] if isinstance(a[0],list) else [(a[0],a[0]+a[1])]
 for chunk in [32,128,512]:
  result=exact(arrs[r['dataset'].split('/')[-1]],spans,*b,chunk)
  assert result['row_sha']==r['sha256']
  results.append(dict(profile='recorded',chunk_rows=chunk,**result))
rng=random.Random(2328)
for name,arr in arrs.items():
 for kind in ['permuted','duplicate','overlap','disjoint','dense']:
  for trial in range(40):
   if kind=='permuted':spans=[(0,200),(300,350),(800,910)];rng.shuffle(spans)
   elif kind=='duplicate':spans=[(rng.randrange(0,800),0) for _ in range(8)];spans=[(x,x+120) for x,_ in spans];spans+=spans[:4];rng.shuffle(spans)
   elif kind=='overlap':
    start=rng.randrange(0,800);spans=[(start+i*7,start+i*7+80) for i in range(10)];rng.shuffle(spans)
   elif kind=='disjoint':
    spans=[(i*100+1,i*100+21) for i in range(10)];rng.shuffle(spans)
   else:
    spans=[(i*50,i*50+50) for i in range(20)];rng.shuffle(spans)
   col=rng.randrange(3);ncol=rng.randrange(1,4-col)
   for chunk in (32,128,512):
    results.append(dict(profile=kind,chunk_rows=chunk,**exact(arr,spans,col,ncol,chunk)))
summary={}
for p in sorted({x['profile'] for x in results}):
 for chunk in (32,128,512):
  a=[x for x in results if x['profile']==p and x['chunk_rows']==chunk]
  summary[f'{p}/{chunk}']={k:sum(x[k] for x in a) for k in ('before_cells','after_cells','caller_runs','union_runs','returned','before_full_grid_upper','after_full_grid_upper')}
out={'producer_commit':manifest['commit'],'recorded_responses':22,'synthetic_selection_cases':400,'actual_source_arrays':{k:hashlib.sha256(v.tobytes()).hexdigest() for k,v in arrs.items()},'exact_cases':len(results),'summary':summary}
(root/'results.json').write_text(json.dumps(out,indent=2)+'\n')
print(json.dumps(out,indent=2))
