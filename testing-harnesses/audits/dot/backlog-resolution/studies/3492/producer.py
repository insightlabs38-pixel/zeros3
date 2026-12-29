import sys,pathlib,json,hashlib,shutil
from safetensors import safe_open
from safetensors.numpy import load_file
import numpy as np
src=pathlib.Path(sys.argv[1]);dst=pathlib.Path(sys.argv[2]);dst.mkdir(exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
out=[]
for f in sorted(src.glob('*/state.safetensors')):
 d=dst/f.parent.name;d.mkdir(exist_ok=True);shutil.copyfile(f,d/f.name)
 with safe_open(str(f),framework='numpy') as r: replay=json.loads(r.metadata()['zeros3.replay.v1'])
 tensors=load_file(str(f));rows=[]
 for n,a in sorted(tensors.items()):
  rows.append(dict(name=n,dir='',format='safetensors',role='parameter' if n.startswith('model.') else 'optimizer',dtype='F64',shape=list(a.shape),sha256=sha(np.ascontiguousarray(a,dtype='<f8').tobytes())))
 m=dict(version=1,producer='numpy-adam-digit-reference-v1',phase='optimizer-complete',step=replay['cursor'],dataset_sha256='5889d26819cf830d070975af3c711419825fa0a078137b3d80b8e7d06bd58da0',sampler={'algorithm':'numpy-integers-with-replacement','minibatches':4,'size':32,'cursor':replay['cursor']},rng=replay['rng'],files=[{'path':'/state.safetensors','sha256':sha(f.read_bytes())}],tensors=rows)
 b=(json.dumps(m,sort_keys=True,separators=(',',':'))+'\n').encode();(d/'training-cut.json').write_bytes(b);out.append({'name':d.name,'manifest_sha':sha(b),'step':m['step'],'state_sha':m['files'][0]['sha256'],'tensor_count':len(rows)})
print(json.dumps(out,indent=2,sort_keys=True))
