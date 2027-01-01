from pathlib import Path
import sys,hashlib,json,zipfile
import numpy as np
from safetensors.numpy import save_file,load_file
sys.path.insert(0,str(Path('studies/5229').resolve()))
from model import trainer
actual,meta,replay=trainer()
root=Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
out=Path('studies/5230/out')
def sha(b):return hashlib.sha256(b).hexdigest()
records=[]
for v,parts in actual.items():
 d=root/f'v{v}';d.mkdir(parents=True,exist_ok=True);mlen=int.from_bytes(parts[1][:4],'little')
 tensors=[{"state0":np.frombuffer(parts[0],dtype='<f8').copy()},{"state1":np.frombuffer(parts[1][4+mlen:],dtype='<f8').copy(),"rng_metadata":np.frombuffer(parts[1][4:4+mlen],dtype=np.uint8).copy()}]
 receipt=dict(format="ZS3-CHECKPOINT-CUT",version=1,producer="actual-cpu-digits-3488",step=v-1,required=["rank0","rank1"],parts=[])
 for p,t in enumerate(tensors):
  name=f'rank{p}.safetensors';path=d/name;save_file(t,path,metadata={"step":str(v-1),"rank":str(p)})
  b=path.read_bytes();receipt['parts'].append(dict(id=f'rank{p}',step=v-1,files=[dict(path=name,bytes=len(b),sha256=sha(b))]))
  records.append(dict(path=f'v{v}/{name}',bytes=len(b),sha256=sha(b)))
  observed=load_file(path);assert all(np.array_equal(x,observed[k]) for k,x in t.items())
 m=root/f'v{v}.manifest.json';m.write_text(json.dumps(receipt,sort_keys=True,separators=(',',':'))+'\n');b=m.read_bytes();records.append(dict(path=m.name,bytes=len(b),sha256=sha(b)))
 a=load_file(d/'rank0.safetensors')['state0'].astype('<f8',copy=False).tobytes();second=load_file(d/'rank1.safetensors');b=second['rng_metadata'].tobytes();r=(a,len(b).to_bytes(4,'little')+b+second['state1'].astype('<f8',copy=False).tobytes());assert r==parts;replay(v,r)
 print('actual Safetensors step',v-1,'parts',len(receipt['parts']),'manifest_sha',sha(m.read_bytes()),'exact')
with zipfile.ZipFile(out/'actual-safetensors-cuts.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=9) as z:
 for r in records:
  i=zipfile.ZipInfo(r['path'],date_time=(2027,1,1,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,(root/r['path']).read_bytes())
(out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'actual-safetensors-cuts.zip').read_bytes()),files=records),indent=2)+'\n')
