import json,pathlib,hashlib,struct
p=json.load(open('studies/3490/out/producer.json'));base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-training3490-a');out=[]
for x in p:
 f=(base/f"{x['seed']}-{x['cut']}"/'state.safetensors').read_bytes();assert len(f)==x['bytes'] and hashlib.sha256(f).hexdigest()==x['sha256']
 n=struct.unpack('<Q',f[:8])[0];m=json.loads(f[8:8+n]);b=f[8+n:]
 for k,v in m.items():
  if k!='__metadata__':
   a,z=v['data_offsets'];assert hashlib.sha256(b[a:z]).hexdigest()==x['tensors'][k]
 out.append(dict(seed=x['seed'],cut=x['cut'],full=len(f),header=n+8,payload=len(b),tensors=len(x['tensors'])))
print(json.dumps(out,indent=2))
