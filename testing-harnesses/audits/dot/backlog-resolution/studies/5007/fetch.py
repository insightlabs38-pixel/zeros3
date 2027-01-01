import pathlib,sys,json,hashlib,tarfile,urllib.request
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
sources=json.loads((pathlib.Path(__file__).resolve().parent/'out/sources.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
for pair,archive,source in sources:
 n=pair.split('/')[-1];target=root/(n+'.mtx')
 if not target.exists():
  p=root/(n+'.tar.gz')
  if not p.exists():
   with urllib.request.urlopen('https://suitesparse-collection-website.herokuapp.com/MM/'+pair+'.tar.gz',timeout=60) as r:b=r.read(32<<20);assert not r.read(1)
   assert sha(b)==archive;p.write_bytes(b)
  assert sha(p.read_bytes())==archive
  with tarfile.open(p,'r:gz') as t:
   members=[m for m in t.getmembers() if m.isfile() and m.name==n+'/'+n+'.mtx'];assert len(members)==1 and members[0].size<64<<20
   b=t.extractfile(members[0]).read()
  assert sha(b)==source;target.write_bytes(b)
 assert sha(target.read_bytes())==source
