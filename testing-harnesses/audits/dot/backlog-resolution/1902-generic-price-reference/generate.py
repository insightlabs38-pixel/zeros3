import tarfile,os,pathlib,hashlib,json,sys
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True,parents=True)
vers=['8.19.0','8.23.0','8.24.0'];archive=[];files=[]
for v in vers:
 p=root/f'curl-{v}.tar.gz';archive.append({'file':p.name,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()});f=tarfile.open(p);files.append({m.name.removeprefix(f'curl-{v}/'):m for m in f.getmembers() if m.isfile() and m.name.endswith(('.c','.h')) and m.size>20000});files[-1]=({k:f.extractfile(m).read() for k,m in files[-1].items()})
allkeys=set(files[0])&set(files[1])&set(files[2]);eligible=[k for k in allkeys if len(set(hashlib.sha256(f[k]).digest() for f in files))==3];sel=sorted(eligible,key=lambda k:(-len(files[2][k]),k))[:6];meta=[]
for i,k in enumerate(sel):
 for v,f in zip(vers,files):
  b=f[k];name=f'{i}-{v}.bin';(out/name).write_bytes(b);meta.append({'file':name,'member':k,'archive':v,'sha256':hashlib.sha256(b).hexdigest(),'bytes':len(b)})
(out/'manifest.json').write_text(json.dumps({'archives':archive,'members':meta},indent=2)+'\n');print(sel)
