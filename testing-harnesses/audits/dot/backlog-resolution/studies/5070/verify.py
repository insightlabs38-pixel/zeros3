import gzip,json,hashlib,decimal,itertools,sys
from pathlib import Path
root=Path(sys.argv[1]);out=Path(sys.argv[2])
for src,name,keys in [
 ('fixtures/pypi4979/events.jsonl.gz','pypi.jsonl',('project','t','v','not-present')),
 ('fixtures/pypi4979/events.jsonl.gz','pypi-mirror.jsonl',('project','t','v','not-present')),
 ('fixtures/sqlite5003/base.jsonl.gz','record.jsonl',('key','missing')),
 ('fixtures/sidecar5015/base.jsonl.gz','sidecar.jsonl',('key','value')),
 ('fixtures/sidecar5015/base.jsonl.gz','plain.jsonl',('key','value'))]:
 h=hashlib.sha256();n=0
 kw=dict(parse_float=decimal.Decimal)
 with gzip.open(root/src,'rb') as f,(out/name).open('rb') as o:
  for raw,got in itertools.zip_longest(f,o):
   assert raw is not None and got is not None
   x=json.loads(raw,**kw);y=json.loads(got,**kw)
   assert y=={k:x[k] for k in sorted(keys) if k in x} and list(y)==sorted(y)
   n+=1;h.update(got)
 print(name,n,h.hexdigest(),'exact')
