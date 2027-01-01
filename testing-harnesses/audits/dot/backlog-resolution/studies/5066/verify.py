import json,gzip,hashlib,decimal,re
from pathlib import Path
decoder=json.JSONDecoder(parse_float=decimal.Decimal)
def skip(s,p):
 while p<len(s) and s[p] in ' \t\r\n':p+=1
 return p
def select(raw,keys):
 s=raw.decode('utf-8');p=skip(s,0);assert s[p]=='{';p=skip(s,p+1);m={}
 while s[p]!='}':
  k,q=decoder.raw_decode(s,p);p=skip(s,q);assert s[p]==':';p=skip(s,p+1)
  _,q=decoder.raw_decode(s,p);m[k]=s[p:q];p=skip(s,q)
  if s[p]!='}':assert s[p]==',';p=skip(s,p+1)
 assert skip(s,p+1)==len(s)
 return ('{'+','.join(json.dumps(k)+':'+m[k] for k in sorted(keys) if k in m)+'}\n').encode()
cases=[
 ('pypi-one','fixtures/pypi4979/events.jsonl.gz',['project']),
 ('pypi-seven','fixtures/pypi4979/events.jsonl.gz',['filename','id','key','project','sha256','t','v']),
 ('sqlite-two','fixtures/sqlite5003/base.jsonl.gz',['key','value']),
 ('sidecar-two','fixtures/sidecar5015/base.jsonl.gz',['key','value']),
 ('wide-four','/tmp/zs-json5066/wide.jsonl.gz',['k00','k07','k21','k63']),
 *[(f'wide-{label}','/tmp/zs-json5066/wide.jsonl.gz',[f'k{i:02d}' for i in range(n)]) for label,n in [('sixteen',16),('sixtyfour',64)]]
]
for label,path,keys in cases:
 h=hashlib.sha256();n=b=0
 with gzip.open(path,'rb') as f:
  for line in f:
   if not line.strip():continue
   q=select(line,keys);h.update(q);n+=1;b+=len(q)
 print(label,n,b,h.hexdigest())
