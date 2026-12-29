import sys,os,json,hashlib,pathlib
import numpy as np
from safetensors.numpy import save_file,load_file
from safetensors import safe_open
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3488'))
from reference import load_digits,pack,decode,step,wire,sha
names=['model.w','model.b','model.v','model.c','adam.m.w','adam.m.b','adam.m.v','adam.m.c','adam.v.w','adam.v.b','adam.v.v','adam.v.c']
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
Xdata=load_digits();X=np.ascontiguousarray(Xdata.data/16,dtype='<f8');Y=Xdata.target
rows=[]
for seed,h in [(17,64),(43,128),(91,192)]:
 r=np.random.default_rng(seed);w=[r.normal(0,.1,(64,h)),np.zeros(h),r.normal(0,.1,(h,10)),np.zeros(10)];parts=w+[np.zeros_like(p) for p in w]*2;cursor=0
 for _ in range(4):parts,cursor,r=step(parts,cursor,r,X,Y)[:3]
 for cut in (4,5):
  body,meta=pack(parts,cursor,r);sub=root/f'{seed}-{cut}';sub.mkdir(exist_ok=True)
  file=sub/'state.safetensors';save_file(dict(zip(names,parts)),str(file),metadata={'zeros3.replay.v1':meta.decode()})
  with safe_open(str(file),framework='numpy') as rd:assert rd.metadata()['zeros3.replay.v1']==meta.decode()
  got=load_file(str(file));assert wire([got[n] for n in names])==body
  nxt=step(*decode(body,meta),X,Y);nb,nm=pack(*nxt[:3]);rows.append(dict(seed=seed,cut=cut,sha256=sha(file.read_bytes()),bytes=file.stat().st_size,tensors={n:sha(wire([p])) for n,p in zip(names,parts)},next_body_sha=sha(nb),next_metadata_sha=sha(nm)))
  parts,cursor,r=nxt[:3]
print(json.dumps(rows,sort_keys=True,indent=2))
