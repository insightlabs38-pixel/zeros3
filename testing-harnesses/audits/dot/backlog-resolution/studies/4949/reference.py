import pathlib,sys,json,hashlib,struct,numpy as np,scipy.io as sio
out=[]
for md,root in [(497, pathlib.Path(sys.argv[1])),(498,pathlib.Path(sys.argv[2]))]:
 manifest='studies/4942/out/source.json' if md==497 else 'studies/4946/out/source.json'
 for a in json.load(open(manifest)):
  raw=(root/a['file']).read_bytes();assert hashlib.sha256(raw).hexdigest()==a['wireSHA'];lines=[l for l in raw.splitlines()[1:]if l and not l.startswith(b'%')];shape=tuple(map(int,lines[0].split()));assert shape[2]==a['stored'];w=a['width'];lower=[]
  for line in lines[1:]:
   r,c,x=line.split();r,c=int(r)-1,int(c)-1;v=int(np.array([float(x)],dtype='<f'+str(w)).view('<u'+str(w))[0]);lower.append((r,c,v))
  lower.sort();h=hashlib.sha256(b'ZeroS3 sparse float bits v1\x00'+struct.pack('<QQQ',a['rows'],a['dim'],w));full=[]
  for r,c,v in lower:
   h.update(struct.pack('<QQQ',r,c,v));full.append((r,c,v))
   if r!=c:full.append((c,r,v^((1<<(w*8-1))if a['mode']=='skew-symmetric' else 0)))
  f=hashlib.sha256(b'ZeroS3 sparse float bits v1\x00'+struct.pack('<QQQ',a['rows'],a['dim'],w));forbidden=False
  for r,c,v in sorted(full):f.update(struct.pack('<QQQ',r,c,v))
  assert f.hexdigest()==a['sourceSHA'];out.append(a|dict(sourceSet='small' if md==497 else 'wide',lowerSHA=h.hexdigest()))
print(json.dumps(out,separators=(',',':')))
