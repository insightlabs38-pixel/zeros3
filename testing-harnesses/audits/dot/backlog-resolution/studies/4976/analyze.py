import json,sys,pathlib,collections
d=pathlib.Path(sys.argv[1]);prior=None
for f in sorted(d.glob('Python-*.jsonl')):
 rows=list(map(json.loads,f.open()));sizes=rows[0]['Chunks'];tail=rows[-1]['TrailingIDs'] or [];r={x['Path']:x for x in rows[1:-1]}
 if prior:
  traces={name:[] for name in ('incumbent','proof','proof_optimistic')}
  for x in rows[1:-1]:
   k=x['Path'];same=k in prior and x['N']==prior[k]['N'] and x['Key']==prior[k]['Key'];assert not same or x['Body']==prior[k]['Body']
   traces['incumbent']+=(x['HeaderIDs'] or [])+(x['BodyIDs'] or [])
   traces['proof']+=(x['HeaderIDs'] or [])+(x['EdgeIDs'] or [])+([] if same else (x['BodyIDs'] or []))
   traces['proof_optimistic']+=(x['HeaderIDs'] or [])+((x['EdgeIDs'] or []) if same else (x['BodyIDs'] or []))
  for name,seq in traces.items():
   seq+=tail
   rec=dict(file=f.name,arm=name,raw_bytes=sum(sizes),requests=len(seq),unique_bytes=sum(sizes[i] for i in set(seq)),unique_chunks=len(set(seq)))
   for cap in (0,1<<20,4<<20,16<<20):
    cache=collections.OrderedDict();n=read=fetch=0
    for i in seq:
     if i in cache:cache.move_to_end(i);continue
     read+=sizes[i];fetch+=1
     if sizes[i]>cap:continue
     while cache and n+sizes[i]>cap:_,v=cache.popitem(last=False);n-=v
     cache[i]=sizes[i];n+=sizes[i]
    rec[str(cap)]={'read_bytes':read,'fetches':fetch}
   print(json.dumps(rec,sort_keys=True))
 prior=r
