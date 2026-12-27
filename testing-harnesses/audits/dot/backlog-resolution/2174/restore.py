"""Restore exact public proof bytes; optionally obtain these nine pinned package files from public official proxy."""
from pathlib import Path
import base64,hashlib,json,sys,urllib.request
d=Path(__file__).parent;out=Path(sys.argv[1]).resolve();out.mkdir(parents=True,exist_ok=True)
for q in json.loads((d/'public-proof-records.json').read_text()):
 p=out/q['path'];b=base64.b64decode(q['base64'],validate=True)
 assert len(b)==q['bytes'] and hashlib.sha256(b).hexdigest()==q['sha256'];p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
if '--modules' in sys.argv:
 for q in json.loads((d.parent/'2173/inputs.json').read_text()):
  if q['path'].startswith('sumdb/'):continue
  url='https://proxy.golang.org/'+q['path'];p=out/q['path']
  with urllib.request.urlopen(url,timeout=60) as r:b=r.read()
  assert len(b)==q['bytes'] and hashlib.sha256(b).hexdigest()==q['sha256'];p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
