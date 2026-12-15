from pathlib import Path
import json, hashlib, subprocess
from urllib.parse import urlsplit
d=Path(__file__).resolve().parent
for alias,spec in json.loads((d/'fixtures.json').read_text()).items():
 assert alias in {'pydantic-core','sqlglot'}
 path=d/'fixtures'/(alias+'.whl')
 path.parent.mkdir(exist_ok=True)
 if not path.exists():
  assert urlsplit(spec['url']).hostname=='files.pythonhosted.org'
  b=subprocess.check_output(['curl','-fsSL','--retry','2','--max-time','35','--max-filesize',str(spec['size']),spec['url']])
  assert len(b)==spec['size'] and hashlib.sha256(b).hexdigest()==spec['sha256']
  p=path.with_suffix('.tmp')
  p.write_bytes(b)
  p.replace(path)
 b=path.read_bytes()
 assert len(b)==spec['size'] and hashlib.sha256(b).hexdigest()==spec['sha256']
 print(alias,len(b),spec['sha256'])
