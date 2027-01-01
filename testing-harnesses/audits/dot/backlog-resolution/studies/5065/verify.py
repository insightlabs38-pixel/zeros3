import gzip,json,hashlib,decimal,itertools
from pathlib import Path
from collections import OrderedDict
root=Path(__file__).resolve().parents[2]
for label,src,keys in [
 ('pypi','fixtures/pypi4979/events.jsonl.gz',('project','t','v','not-present')),
 ('record','fixtures/sqlite5003/base.jsonl.gz',('key','missing')),
 ('sidecar','fixtures/sidecar5015/base.jsonl.gz',('key','value'))]:
 p=Path('/tmp/zs-json5065')/f'{label}-1.jsonl'
 a=p.with_name(f'{label}-0.jsonl')
 h=hashlib.sha256(); n=0
 kw=dict(parse_float=decimal.Decimal,parse_int=int)
 with gzip.open(root/src,'rb') as inp,p.open('rb') as out,a.open('rb') as stock:
  for raw,got,old in itertools.zip_longest((x for x in inp if x.strip()),out,stock):
   assert raw is not None and got is not None and old is not None
   x=json.loads(raw,**kw); y=json.loads(got,**kw)
   assert y=={k:x[k] for k in sorted(keys) if k in x} and got==old
   assert list(y)==sorted(y)
   h.update(got);n+=1
 print(label,'rows',n,'sha256',h.hexdigest(),'source_sha256',hashlib.sha256((root/src).read_bytes()).hexdigest())
