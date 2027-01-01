from pathlib import Path
import json,hashlib
import numpy as np,nibabel as nib
def sha(a):return hashlib.sha256(np.ascontiguousarray(a,dtype='<c16').tobytes()).hexdigest()
rows=[]
for x in json.load(open('studies/5276/out/producer.json')):
 if x['code']not in(32,1792):continue
 im=nib.load(Path('/tmp/zs-nifti-compound5276-restored')/x['label']);p=im.dataobj;a=p.get_unscaled();external=np.asarray(p,dtype=np.complex128);raw=a.astype(np.complex128);raw=raw*p.slope+p.inter;assert np.array_equal(raw,external)
 q=[]
 for v in x['queries']:
  s=tuple(slice(l,h)for l,h in zip(v['lo'],v['hi']));q.append(dict(lo=v['lo'],hi=v['hi'],sha=sha(external[s])))
 rows.append(dict(label=x['label'],whole=sha(external),queries=q))
print(json.dumps(rows,indent=2,sort_keys=True))
