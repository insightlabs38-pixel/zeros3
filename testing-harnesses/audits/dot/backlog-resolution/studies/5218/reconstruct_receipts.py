from pathlib import Path
import json,hashlib,sys,gzip
old=Path('studies/5204/out/native-receipts.jsonl.gz');source=gzip.decompress(old.read_bytes())
out=Path('studies/5218/out');p=out/'native-receipts.jsonl'
if sys.argv[1]=='capture':
 a=[json.loads(l) for l in source.splitlines()];b=[json.loads(l) for l in p.read_bytes().splitlines()]
 assert len(a)==len(b)==10
 refs=[]
 for x,y in zip(a,b):
  assert {k:v for k,v in x.items() if k!='commitment'}=={k:v for k,v in y.items() if k!='commitment'}
  refs.append(dict(store=y['store'],phase=y['phase'],commitment=y['commitment']))
 (out/'receipt-delta.json').write_text(json.dumps(dict(source_sha256=hashlib.sha256(source).hexdigest(),result_sha256=hashlib.sha256(p.read_bytes()).hexdigest(),rows=refs),indent=2)+'\n')
else:assert sys.argv[1]=='verify'
m=json.loads((out/'receipt-delta.json').read_text());assert hashlib.sha256(source).hexdigest()==m['source_sha256']
a=[json.loads(l) for l in source.splitlines()]
for x,y in zip(a,m['rows']):
 assert x['store']==y['store'] and x['phase']==y['phase'];x['commitment']=y['commitment']
b=''.join(json.dumps(x,separators=(',',':'),ensure_ascii=False)+'\n' for x in a).encode()
assert hashlib.sha256(b).hexdigest()==m['result_sha256']
if p.exists():assert p.read_bytes()==b
else:p.write_bytes(b)
print('exact source native receipts via commitment delta',len(a),len(b),m['result_sha256'])
