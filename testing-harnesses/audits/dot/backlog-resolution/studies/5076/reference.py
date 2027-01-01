from pathlib import Path
import json,hashlib,collections
import pyarrow.parquet as pq,pyarrow.orc as orc
from fastavro import reader
from decoder import variant
root=Path(__file__).resolve().parents[2]/'fixtures/impala5076'
for p in sorted(root.rglob('*')):
 if not p.is_file() or 'data' not in p.relative_to(root).parts or p.suffix not in ('.parquet','.orc','.avro'):continue
 if p.suffix=='.parquet':rows=pq.ParquetFile(p).read().to_pylist()
 elif p.suffix=='.orc':rows=orc.ORCFile(p).read().to_pylist()
 else:
  with p.open('rb') as f:rows=list(reader(f))
 counts=collections.Counter();decoded=[]
 def walk(x,loc):
  if isinstance(x,dict) and set(x)=={'metadata','value'} and isinstance(x['metadata'],bytes) and isinstance(x['value'],bytes):
   v,stats=variant(x['metadata'],x['value']);counts.update({k:v for k,v in stats.items() if k!='max_depth'});counts['max_depth']=max(counts['max_depth'],stats['max_depth']);counts['actual_variants']+=1
   decoded.append(dict(path=loc,value=v,stats=stats,metadata_sha=hashlib.sha256(x['metadata']).hexdigest(),value_sha=hashlib.sha256(x['value']).hexdigest(),metadata_bytes=len(x['metadata']),value_bytes=len(x['value'])))
  elif isinstance(x,dict):
   for k,v in x.items():walk(v,loc+[k])
  elif isinstance(x,(list,tuple)):
   for i,v in enumerate(x):walk(v,loc+[i])
  elif x is None:counts['null_native_values']+=1
 for i,r in enumerate(rows):walk(r,[i,r.get('id'),r.get('descr')])
 print(json.dumps(dict(path=str(p.relative_to(root)),rows=len(rows),sha256=hashlib.sha256(p.read_bytes()).hexdigest(),counts=dict(counts),decoded=decoded),sort_keys=True,ensure_ascii=False),flush=True)
