import hashlib,json,pathlib,tarfile
base=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path('/tmp/zs-caida5484/windows');out.mkdir(parents=True,exist_ok=True)
p=pathlib.Path('/tmp/zs-caida5484/as-caida.tar.gz')
assert hashlib.sha256(p.read_bytes()).hexdigest()=='6e06d0f4345d9e7f30bbe44bad9f67424abb956f8324bc2ce99c76a852f6c116'
windows=json.load(open(base/'5484/out/windows.json'));wanted={s['name']:s['sha256']for w in windows for s in w['snapshots']}
assert len(wanted)==14
with tarfile.open(p,'r:gz') as z:
 for e in z:
  if e.name not in wanted:continue
  assert e.isfile() and '/' not in e.name
  b=z.extractfile(e).read();assert hashlib.sha256(b).hexdigest()==wanted[e.name]
  pair={}
  for l in b.splitlines():
   if l.startswith(b'#') or not l.strip():continue
   a,c,k=map(int,l.split());assert (a,c) not in pair
   pair[a,c]=k
  (out/e.name).write_bytes(b);print(e.name,len(pair),wanted[e.name])
assert all(hashlib.sha256((out/k).read_bytes()).hexdigest()==h for k,h in wanted.items())
