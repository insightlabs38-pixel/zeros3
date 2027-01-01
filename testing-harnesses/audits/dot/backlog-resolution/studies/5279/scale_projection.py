from pathlib import Path
import json,hashlib
import numpy as np,nibabel as nib
rows=[]
for x in json.load(open('studies/5274/out/expected.json')):
 im=nib.load(Path(f"/tmp/zs-cifti{x['study']}-restored")/x['label']);data=np.asarray(im.dataobj,dtype=np.float64);queries=[]
 for q in x['queries']:
  s=np.ix_(*[np.array(a,dtype=np.int64)for a in q['positions']]);queries.append(hashlib.sha256(np.ascontiguousarray(data[s],dtype='<f8').tobytes()).hexdigest())
 rows.append(dict(study=x['study'],label=x['label'],whole_sha=hashlib.sha256(np.ascontiguousarray(data,dtype='<f8').tobytes()).hexdigest(),projected_sha=queries))
print(json.dumps(rows,indent=2,sort_keys=True))
