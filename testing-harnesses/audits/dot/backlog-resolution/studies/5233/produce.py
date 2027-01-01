from pathlib import Path
import sys,json,hashlib
import numpy as np, sklearn, safetensors
from sklearn.datasets import load_digits
from safetensors.numpy import save_file
sys.path.insert(0,str(Path('studies/5229').resolve()))
from trainer3488 import pack,decode,step
def sha(b):return hashlib.sha256(b).hexdigest()
def oracle():
 d=load_digits();X=np.ascontiguousarray(d.data/16,dtype='<f8');Y=d.target;r=np.random.default_rng(91);h=1024
 w=[r.normal(0,.1,(64,h)),np.zeros(h),r.normal(0,.1,(h,10)),np.zeros(10)]
 a=w+[np.zeros_like(p) for p in w]*2;n=0
 for v in range(3):
  b,m=pack(a,n,r);next_state=step(*decode(b,m),X,Y);bb,mm=pack(*next_state[:3])
  yield v,b,m,(bb,mm,next_state[4]),X,Y
  a,n,r=next_state[:3]
def main():
 root=Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=False);report=[]
 for v,b,m,(bb,mm,loss),_,_ in oracle():
  d=root/f'v{v}';d.mkdir(); arr=np.frombuffer(b,dtype='<f8')
  manifest=dict(format='ZS3-CHECKPOINT-CUT',version=1,producer='actual-cpu-digits-3488-width1024-ranks8',step=v,required=[f'rank{i}' for i in range(8)],parts=[])
  for i,a in enumerate(np.array_split(arr,8)):
   name=f'rank{i}.safetensors';p=d/name;ts={'state':a.copy()}
   if i==7:ts['rng_metadata']=np.frombuffer(m,dtype=np.uint8).copy()
   save_file(ts,p,metadata={'step_rank':f'{v}:{i}'})
   payload=p.read_bytes();manifest['parts'].append(dict(id=f'rank{i}',step=v,files=[dict(path=name,bytes=len(payload),sha256=sha(payload))]))
  path=root/f'v{v}.manifest.json';path.write_text(json.dumps(manifest,sort_keys=True,separators=(',',':'))+'\n')
  report.append(dict(step=v,body_bytes=len(b),metadata_bytes=len(m),input_sha=sha(b),manifest_sha=sha(path.read_bytes()),files=manifest['parts'],next_body_sha=sha(bb),next_metadata_sha=sha(mm),next_loss=float(loss)))
 print(json.dumps(dict(numpy=np.__version__,sklearn=sklearn.__version__,safetensors=safetensors.__version__,steps=report),indent=2,sort_keys=True))
if __name__=='__main__':main()
