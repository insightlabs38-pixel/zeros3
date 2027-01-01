from pathlib import Path
import sys,json,hashlib,shutil,tempfile
import numpy as np
from safetensors.numpy import load_file
from produce import oracle,decode,step
def sha(b):return hashlib.sha256(b).hexdigest()
def exact(d,m):
 j=json.loads(m.read_text());assert j['format']=='ZS3-CHECKPOINT-CUT' and j['version']==1
 names=set();ids=set();pieces={};meta=None
 for p in j['parts']:
  assert p['step']==j['step'] and p['id'] not in ids;ids.add(p['id'])
  assert len(p['files'])==1
  f=p['files'][0];name=f['path'];assert name not in names;names.add(name);b=(d/name).read_bytes();assert len(b)==f['bytes'] and sha(b)==f['sha256']
  observed=load_file(d/name);pieces[p['id']]=observed['state'].astype('<f8',copy=False).tobytes()
  if p['id']=='rank7':meta=observed['rng_metadata'].tobytes()
 assert ids==set(j['required'])=={f'rank{i}' for i in range(8)} and names=={p.name for p in d.iterdir()} and meta is not None
 return j['step'],b''.join(pieces[f'rank{i}'] for i in range(8)),meta
def refuse(name,fn):
 try:fn()
 except (AssertionError,FileNotFoundError,ValueError):return name
 raise AssertionError(name)
def main():
 root=Path(sys.argv[1]);ret=[]
 for v,b,m,(bb,mm,loss),X,Y in oracle():
  got,raw,meta=exact(root/f'v{v}',root/f'v{v}.manifest.json');assert (got,raw,meta)==(v,b,m)
  a,n,r,_,l=step(*decode(raw,meta),X,Y);from produce import pack
  assert pack(a,n,r)==(bb,mm) and l==loss
  ret.append(dict(step=v,exact=True,body_bytes=len(raw),next_body_sha=sha(bb),next_metadata_sha=sha(mm),next_loss=float(loss)))
 negative=[]
 with tempfile.TemporaryDirectory(dir='/tmp') as tmp:
  d=Path(tmp)/'files';shutil.copytree(root/'v2',d);m=root/'v2.manifest.json'
  old=root/'v1'/'rank0.safetensors';new=root/'v2'/'rank0.safetensors'
  assert old.stat().st_size==new.stat().st_size and load_file(old)['state'].shape==load_file(new)['state'].shape and old.read_bytes()!=new.read_bytes()
  shutil.copyfile(old,d/old.name);negative.append(refuse('same size and shape stale rank',lambda:exact(d,m)))
  shutil.copyfile(new,d/new.name);(d/'rank1.safetensors').unlink();negative.append(refuse('missing rank',lambda:exact(d,m)))
  shutil.copyfile(root/'v2'/'rank1.safetensors',d/'rank1.safetensors');shutil.copyfile(new,d/'extra.safetensors');negative.append(refuse('extra valid rank',lambda:exact(d,m)));(d/'extra.safetensors').unlink()
  j=json.loads(m.read_text());j['parts'][0]['step']=1;bad=Path(tmp)/'bad.json';bad.write_text(json.dumps(j));negative.append(refuse('declared wrong step',lambda:exact(d,bad)))
 print(json.dumps(dict(replays=ret,refused=negative),indent=2,sort_keys=True))
if __name__=='__main__':main()
