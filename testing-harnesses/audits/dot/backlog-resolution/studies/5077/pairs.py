from pathlib import Path
import json,gzip,base64,hashlib,pyarrow.parquet as pq,pyarrow.orc as orc
from fastavro import reader
root=Path(__file__).resolve().parents[2];src=root/'fixtures/impala5076'
expected={x['path']:x for x in map(json.loads,(root/'studies/5076/out/reference.jsonl').open())}
out=Path('/tmp/zs-variant5077/pairs.jsonl.gz')
out.parent.mkdir(exist_ok=True)
def normalize(v):
 if isinstance(v,dict):
  return {k:normalize(x) for k,x in v.items() if not (v.get('t')=='float' and k=='v')}
 if isinstance(v,list):return [normalize(x) for x in v]
 return v
n=0
with out.open('wb') as raw,gzip.GzipFile(fileobj=raw,mode='wb',mtime=0,filename='') as g:
 for name,x in expected.items():
  p=src/name
  if p.suffix=='.parquet':rows=pq.ParquetFile(p).read().to_pylist()
  elif p.suffix=='.orc':rows=orc.ORCFile(p).read().to_pylist()
  else:
   with p.open('rb') as f:rows=list(reader(f))
  by={tuple(z['path']):z for z in x['decoded']}
  def walk(v,loc):
   global n
   if isinstance(v,dict) and set(v)=={'metadata','value'} and isinstance(v['metadata'],bytes) and isinstance(v['value'],bytes):
    expected=by.pop(tuple(loc));assert hashlib.sha256(v['metadata']).hexdigest()==expected['metadata_sha'] and hashlib.sha256(v['value']).hexdigest()==expected['value_sha']
    r=dict(source=name,path=loc,metadata=base64.b64encode(v['metadata']).decode(),value=base64.b64encode(v['value']).decode(),expected=normalize(expected['value']),stats=expected['stats'])
    g.write((json.dumps(r,sort_keys=True,ensure_ascii=False,separators=(',',':'))+'\n').encode());n+=1
   elif isinstance(v,dict):
    for k,x in v.items():walk(x,loc+[k])
   elif isinstance(v,(list,tuple)):
    for i,x in enumerate(v):walk(x,loc+[i])
  for i,r in enumerate(rows):walk(r,[i,r.get('id'),r.get('descr')])
  assert not by
print(n,hashlib.sha256(out.read_bytes()).hexdigest(),out.stat().st_size)
