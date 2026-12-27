from pathlib import Path
import hashlib,json,shutil
import numpy as np,zarr
base=Path('/tmp/zs-resume/studies');orig=base/'2110/v2';d=base/'2144';expected=json.loads((base/'2142/results.json').read_text())
def digest(a):
 a=np.asarray(a);return hashlib.sha256(a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes(order='C')).hexdigest()
def files(p):return {str(f.relative_to(p)):hashlib.sha256(f.read_bytes()).hexdigest() for f in p.rglob('*') if f.is_file()}
def changed(a,b):return sorted(k for k in a.keys()|b.keys() if a.get(k)!=b.get(k))
results=[]
for name in ('gzip-f','raw-c','sparse'):
 p=d/name
 if p.exists():shutil.rmtree(p)
 shutil.copytree(orig/name,p)
 a=zarr.open_array(str(p),mode='r+');old=tuple(map(int,a.shape));small=(33,18,40);chunks=tuple(map(int,a.chunks));meta=json.loads((p/'.zarray').read_text());sep=meta.get('dimension_separator','.')
 before=files(p);partial=outside=inside=0;writes=0
 for q in before:
  pieces=q.split(sep)
  if len(pieces)!=len(chunks) or any(not x.isdigit() for x in pieces):continue
  c=tuple(map(int,pieces));lo=tuple(x*y for x,y in zip(c,chunks));hi=tuple(min(l+w,s) for l,w,s in zip(lo,chunks,old))
  if any(l>=h for l,h in zip(lo,hi)):raise AssertionError('fixture old invalid cell')
  if any(l>=s for l,s in zip(lo,small)):outside+=1;continue
  if all(h<=s for h,s in zip(hi,small)):inside+=1;continue
  partial+=1
  # Clear only the clipped area of each *existing* partially intersecting cell.
  # Disjoint axis slabs avoid touching values that are retained; fully outside
  # cells are removed by ordinary resize with zero codec writes.
  for i in range(len(lo)):
   if hi[i]<=small[i]:continue
   sel=[]
   for j in range(len(lo)):
    if j<i:sel.append(slice(lo[j],min(hi[j],small[j])))
    elif j==i:sel.append(slice(max(lo[j],small[j]),hi[j]))
    else:sel.append(slice(lo[j],hi[j]))
   a[tuple(sel)]=a.fill_value;writes+=1
 clear=files(p);a.resize(small);shrunk=files(p);smallsha=digest(a[...]);a.resize(old);grow=files(p);bigsha=digest(a[...])
 ex=next(x for x in expected if x['name']==name and x['mode']=='cleared-edge')
 assert smallsha==ex['shrunk'] and bigsha==ex['strict_expected']
 q=dict(name=name,inside=inside,partial=partial,outside=outside,write_calls=writes,clear_changed=len(changed(before,clear)),naive_clear_changed=len(ex['changed_clear']),resize_changed=len(changed(clear,shrunk)),grow_changed=len(changed(shrunk,grow)),actual_shrink_sha=smallsha,actual_regrown_sha=bigsha)
 results.append(q);print(json.dumps(q),flush=True)
(d/'results.json').write_text(json.dumps(results,indent=2))
