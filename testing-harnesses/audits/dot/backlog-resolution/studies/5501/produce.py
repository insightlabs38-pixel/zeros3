import pathlib,tarfile,struct,hashlib,json
root=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path('/tmp/zs-simd5501');out.mkdir(parents=True,exist_ok=True)
p=pathlib.Path('/tmp/zs-siftsmall5313.tgz');assert hashlib.sha256(p.read_bytes()).hexdigest()=='df5907f88abf25ea8a4ead853266f8405b27f43e64bc306be32dc5531d1e7a93'
with tarfile.open(p,'r:gz')as z:
 for name,total in [('base',4096),('query',100)]:
  b=z.extractfile('siftsmall_'+name+'.fvecs').read();fmt=struct.Struct('<i128f');assert len(b)%fmt.size==0
  o=bytearray()
  for i,row in enumerate(fmt.iter_unpack(b)):
   if i>=total:break
   d,*v=row;assert d==128 and all(x==int(x)and 0<=x<256 for x in v);o.extend(map(int,v))
  assert len(o)==128*total;(out/(name+'.bin')).write_bytes(o)
windows=json.load(open(root/'5484/out/windows.json'));d=pathlib.Path('/tmp/zs-caida5484/windows');ops=[]
for w in windows:
 prev=None
 for shot in w['snapshots']:
  raw=(d/shot['name']).read_bytes();assert hashlib.sha256(raw).hexdigest()==shot['sha256']
  cur={tuple(map(int,l.split()))for l in raw.splitlines()if l.strip()and not l.startswith(b'#')}
  if prev is not None:
   changes=sorted([(e,0)for e in prev-cur]+[(e,1)for e in cur-prev])
   ops.extend(x[1]for x in changes)
  prev=cur
b=bytearray((len(ops)+3)//4)
for i,x in enumerate(ops):b[i//4]|=x<<(2*(i%4))
(out/'ops.bin').write_bytes(b);(out/'ops.count').write_text(str(len(ops))+'\n')
for p in sorted(out.iterdir()):
 print(p.name,len(p.read_bytes()),hashlib.sha256(p.read_bytes()).hexdigest())
