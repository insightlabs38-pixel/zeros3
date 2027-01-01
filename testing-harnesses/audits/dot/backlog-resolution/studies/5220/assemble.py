from pathlib import Path
import hashlib,os,sys,shutil,json
r=Path(sys.argv[1]);r.mkdir(parents=True,exist_ok=True)
cases={'scale':('scale_v3',Path(sys.argv[2])/'scale_v3'), 'typed':('typed_v3',Path(sys.argv[3])/'typed_v3')}
trans=Path(sys.argv[4])
oracle={x['path']:x for x in json.loads(Path('studies/5214/out/oracle.json').read_text())}
for label,(name,source) in cases.items():
 for codec in ('null','snappy','zstandard'):
  d=r/label/codec/name
  for p in (source/'data').iterdir():
   dst=d/'data'/p.name;dst.parent.mkdir(parents=True,exist_ok=True)
   if dst.exists():assert dst.read_bytes()==p.read_bytes()
   else:os.link(p,dst)
  current=(source/'metadata/current.txt').read_text().strip()
  for p in [source/'metadata/current.txt',source/'metadata'/current]:
   dst=d/'metadata'/p.name;dst.parent.mkdir(parents=True,exist_ok=True)
   if dst.exists():assert dst.read_bytes()==p.read_bytes()
   else:shutil.copyfile(p,dst)
  for p in (trans/label/codec).iterdir():
   key=f'{label}/{codec}/{p.name}';b=p.read_bytes();assert len(b)==oracle[key]['bytes'] and hashlib.sha256(b).hexdigest()==oracle[key]['sha256']
   dest=d/'metadata'/p.name
   if dest.exists():assert dest.read_bytes()==b
   else:dest.write_bytes(b)
  print(label,codec,'complete',len(list((d/'data').iterdir())),'data files',len(list((d/'metadata').iterdir())),'metadata files')
  if label=='scale':
   p=source/'data-map.tsv';dst=d/'data-map.tsv'
   if dst.exists():assert dst.read_bytes()==p.read_bytes()
   else:shutil.copyfile(p,dst)
