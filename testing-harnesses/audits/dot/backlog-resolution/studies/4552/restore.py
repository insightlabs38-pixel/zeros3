"""Recover exact retained original external NTFS images sparsely and independently read streams."""
import pathlib,sys,json,hashlib,gzip,subprocess,os
root=pathlib.Path(sys.argv[1]);tools=pathlib.Path(sys.argv[2]).absolute()/'root';root.mkdir(exist_ok=True)
env=dict(os.environ,LD_LIBRARY_PATH=str(tools/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8')
sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for n in (4540,4542,4544,4547,4550):
 base=root/str(n);base.mkdir(exist_ok=True)
 for q in json.load(open(f'studies/{n}/out/result.json'))['rows']:
  folder=pathlib.Path(q['file']).parent.name;archive=pathlib.Path(f'studies/{n}/fixtures/{folder}.ntfs.gz');assert sha(archive.read_bytes())==q['gzipSHA'];p=base/q['file'];p.parent.mkdir(exist_ok=True);h=hashlib.sha256();length=0
  with gzip.open(archive,'rb') as f,p.open('wb') as o:
   while True:
    b=f.read(65536)
    if not b:break
    h.update(b);length+=len(b)
    if any(b):o.write(b)
    else:o.seek(len(b),1)
   o.truncate(length)
  assert length==q['fileBytes'] and h.hexdigest()==q['fileSHA']
  for a in q['files']:
   args=['-n',a.get('stream')] if a.get('stream') else [];z=subprocess.check_output([str(tools/'usr/bin/ntfscat'),*args,str(p),'/'+a['name']],env=env,stderr=subprocess.PIPE);assert len(z)==a['bytes'] and sha(z)==a['sha']
  rows.append(dict(study=n,file=q['file'],sha=q['fileSHA'],streams=len(q['files'])))
print(json.dumps(rows,separators=(',',':')))
