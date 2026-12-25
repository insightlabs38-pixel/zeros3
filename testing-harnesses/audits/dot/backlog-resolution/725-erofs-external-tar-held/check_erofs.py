"""Independent tar parser and official EROFS extraction of the actual native exports."""
from pathlib import Path
import hashlib,json,sys,tarfile,subprocess
tar,index,plan,output,family=Path(sys.argv[1]),Path(sys.argv[2]),json.loads(Path(sys.argv[3]).read_text()),Path(sys.argv[4]),sys.argv[5]
tool=Path('/tmp/zs-erofs725-tool/usr/bin')
files={x['path']:x for x in plan['files']};dirs=set(plan['directories'])
def readhash(f):
 h=hashlib.sha256();n=0
 for b in iter(lambda:f.read(1<<20),b''):h.update(b);n+=len(b)
 return n,h.hexdigest()
with tarfile.open(tar,'r:') as t:
 assert {x.name for x in t.getmembers() if x.isfile()}==set(files)
 assert {x.name for x in t.getmembers() if x.isdir()}==dirs
 for x in t.getmembers():
  if x.isfile():
   p=files[x.name];assert x.offset_data==p['off'] and x.offset_data%4096==0
   with t.extractfile(x) as f:assert readhash(f)==(p['size'],p['sha256']),x.name
idx2=output.parent/'regen.erofs'
uuid='72500000-0000-4000-8000-00000000000'+('1' if family=='A' else '2')
r=subprocess.run([str(tool/'mkfs.erofs'),'--tar=i','--sort=none','-T1767225600','--mkfs-time','-U',uuid,str(idx2),str(tar)],capture_output=True,check=True,text=True)
print(r.stdout.strip().splitlines()[-4:])
a=index.read_bytes();b=idx2.read_bytes()
assert a==b,('metadata differs with actual payload',hashlib.sha256(a).hexdigest(),hashlib.sha256(b).hexdigest())
print('official tar index byte-identical from header-only and actual full source payload',len(a),hashlib.sha256(a).hexdigest())
r=subprocess.run([str(tool/'fsck.erofs'),'--device='+str(tar),'--extract='+str(output),'--no-preserve',str(index)],capture_output=True,check=True,text=True)
print(r.stdout.strip())
actual={str(p.relative_to(output)) for p in output.rglob('*') if p.is_file()}
actual_dirs={str(p.relative_to(output)) for p in output.rglob('*') if p.is_dir()}
assert actual==set(files),(actual^set(files))
assert actual_dirs==dirs,(actual_dirs^dirs)
for name,p in files.items():
 with (output/name).open('rb') as f:assert readhash(f)==(p['size'],p['sha256']),name
print('official EROFS split external data extraction, all file names and full SHA PASS',len(files),len(dirs))
