from pathlib import Path
import sys,json,hashlib,shutil,tempfile,os
from safetensors.numpy import load_file
sys.path.insert(0,str(Path('studies/5229').resolve()))
from model import trainer
def verify(d,manifest):
 m=json.loads(manifest.read_text());assert m['format']=='ZS3-CHECKPOINT-CUT' and m['version']==1
 seen=set();ids=set()
 for p in m['parts']:
  assert p['step']==m['step'] and p['id'] not in ids;ids.add(p['id'])
  for f in p['files']:
   name=f['path'];assert name not in seen;seen.add(name);b=(d/name).read_bytes()
   assert len(b)==f['bytes'] and hashlib.sha256(b).hexdigest()==f['sha256']
 assert ids==set(m['required']) and seen=={p.name for p in d.iterdir() if p.is_file()}
 return m['step']
def readparts(d):
 a=load_file(d/'rank0.safetensors')['state0'].astype('<f8',copy=False).tobytes();second=load_file(d/'rank1.safetensors');b=second['rng_metadata'].tobytes();return (a,len(b).to_bytes(4,'little')+b+second['state1'].astype('<f8',copy=False).tobytes())
def main():
 root=Path(sys.argv[1]);actual,_,replay=trainer();cases=0
 for v in (1,2,3):
  d=root/f'v{v}';m=root/f'v{v}.manifest.json';assert verify(d,m)==v-1
  p=readparts(d);assert p==actual[v];replay(v,p);cases+=1
 with tempfile.TemporaryDirectory(prefix='zs-cut-oracle-',dir='/tmp') as tmp:
  d=Path(tmp)
  for p in (root/'v2').iterdir():shutil.copyfile(p,d/p.name)
  # Both individually valid Safetensors with identical tensor shapes; wrong version payload.
  shutil.copyfile(root/'v1'/'rank1.safetensors',d/'rank1.safetensors')
  a=load_file(root/'v2'/'rank1.safetensors');b=load_file(d/'rank1.safetensors')
  assert set(a)==set(b) and all(a[k].shape==b[k].shape or k=='rng_metadata' for k in a)
  def refuse(label,fn):
   try:fn()
   except (AssertionError,ValueError,FileNotFoundError):print(label,'refused')
   else:raise AssertionError(label)
  refuse('mixed valid files',lambda:verify(d,root/'v2.manifest.json'))
  shutil.copyfile(root/'v2'/'rank1.safetensors',d/'rank1.safetensors')
  (d/'extra.safetensors').write_bytes((d/'rank1.safetensors').read_bytes());refuse('extra valid file',lambda:verify(d,root/'v2.manifest.json'));(d/'extra.safetensors').unlink()
  (d/'rank0.safetensors').unlink();refuse('missing part',lambda:verify(d,root/'v2.manifest.json'))
  shutil.copyfile(root/'v2'/'rank0.safetensors',d/'rank0.safetensors')
  m=json.loads((root/'v2.manifest.json').read_text());m['parts'][1]['step']=0;bad=root/'oracle-bad.json';bad.write_text(json.dumps(m));refuse('mixed declared step',lambda:verify(d,bad));bad.unlink()
 print('exact actual producer replay',cases)
if __name__=='__main__':main()
