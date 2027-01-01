from pathlib import Path,PurePosixPath
import json,hashlib,zipfile,sys
from persist import check
from model import trainer
out=Path('studies/5229/out');dest=Path(sys.argv[1]);dest.mkdir(parents=True,exist_ok=True);m=json.loads((out/'actual-checkpoint-manifest.json').read_text());a=out/'actual-checkpoints.zip';assert hashlib.sha256(a.read_bytes()).hexdigest()==m['zip_sha256']
actual,meta,replay=trainer()
with zipfile.ZipFile(a) as z:
 assert set(z.namelist())=={r['file'] for r in m['files']}
 for r in m['files']:
  p=PurePosixPath(r['file']);assert len(p.parts)==1 and not p.is_absolute() and '..' not in p.parts
  b=z.read(str(p));assert len(b)==r['bytes'] and hashlib.sha256(b).hexdigest()==r['sha256']
  target=dest/p
  if target.exists():assert target.read_bytes()==b
  else:target.write_bytes(b)
for v,parts in actual.items():
 values=[check((dest/f'p{p}-v{v}').read_bytes(),p,v) for p in (0,1)];assert tuple(values)==parts;replay(v,values)
print('exact archive frames',len(m['files']),'actual next-step replays',len(actual))
