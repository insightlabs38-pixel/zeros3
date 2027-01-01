import json,sys,pathlib,collections
d=pathlib.Path(sys.argv[1]);prior=None
for f in sorted(d.glob('Python-*.jsonl')):
 r={x['Path']:x for x in map(json.loads,f.open())}
 assert len(r)>4000
 if prior:
  out=collections.Counter()
  for k,x in r.items():
   out['files']+=1;out['bytes']+=x['N']
   if k not in prior:continue
   y=prior[k]
   body=x['Body']==y['Body'] and x['N']==y['N']
   key=x['Key']==y['Key'] and x['N']==y['N']
   assert not key or body
   if body:out['equal_files']+=1;out['equal_bytes']+=x['N']
   if key:
    out['proof_files']+=1;out['proof_bytes']+=x['N'];out['edge_bytes']+=x['EdgeBytes'];out['edge_chunk_bytes_no_cache']+=x['EdgeChunkBytes']
    if x['EdgeBytes']<x['N']:out['contained_chunk_files']+=1;out['contained_chunk_bytes']+=x['N'];out['contained_edge_bytes']+=x['EdgeBytes']
  print(json.dumps(dict(file=f.name,**out),sort_keys=True))
 prior=r
