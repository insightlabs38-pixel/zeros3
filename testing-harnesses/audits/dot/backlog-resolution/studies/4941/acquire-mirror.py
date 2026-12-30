import pathlib,sys,hashlib,urllib.request,json,tarfile,io
dest=pathlib.Path(sys.argv[1]);dest.mkdir(exist_ok=True);base='https://suitesparse-collection-website.herokuapp.com/MM/HB/';out=[]
for name in ['bcsstk14','bcsstk16','plat362','plsk1919','plskz362']:
 url=base+name+'.tar.gz';p=dest/(name+'.tar.gz')
 if not p.exists():
  with urllib.request.urlopen(url,timeout=30) as r:b=r.read(16*1024*1024+1)
  assert len(b)<=16*1024*1024;p.write_bytes(b)
 b=p.read_bytes()
 with tarfile.open(fileobj=io.BytesIO(b),mode='r:gz') as t:
  members=[m for m in t.getmembers() if m.isfile() and m.name==name+'/'+name+'.mtx'];assert len(members)==1 and members[0].size<=64*1024*1024;raw=t.extractfile(members[0]).read()
 (dest/(name+'.mtx')).write_bytes(raw);out.append(dict(name=name,url=url,archiveSHA=hashlib.sha256(b).hexdigest(),wireSHA=hashlib.sha256(raw).hexdigest(),archiveBytes=len(b),wireBytes=len(raw),header=raw.splitlines()[0].decode()))
print(json.dumps(out,separators=(',',':')))
