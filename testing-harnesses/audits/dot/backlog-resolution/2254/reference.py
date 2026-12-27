import hashlib,json,sys,pathlib,random,os,bisect
root=pathlib.Path(sys.argv[1])
paths=sorted(p for p in root.rglob('*') if p.is_file() and p.suffix in ('.go','.s','.h','.c','.txt'))[:8192]
assert len(paths)>4096
def enc(v):return json.dumps(v,sort_keys=True,separators=(',',':'),ensure_ascii=False).encode()
def h(b):return hashlib.sha256(b).hexdigest()
entries={}
for p in paths:
 b=p.read_bytes()
 entries[str(p.relative_to(root))]={'version':h(str(p.relative_to(root)).encode()+b)[:32],'etag':hashlib.md5(b,usedforsecurity=False).hexdigest(),'size':len(b),'sha256':h(b)}
keys=sorted(entries)
values=[entries[k] for k in keys]
base={'store':'deterministic-model','bucket':'go-source','cursor':'page0','through':0,'objects':entries,'pending':[],'versioned':False}
print('actual source files',len(keys),'bytes',sum(x['size'] for x in values),'initial canonical',len(enc(base)))
rng=random.Random(2254)
schedules={
 'idle': [],
 'sparse':[keys[i] for i in rng.sample(range(len(keys)),8)],
 'clustered':keys[len(keys)//2:len(keys)//2+128],
 'random':[keys[i] for i in rng.sample(range(len(keys)),128)],
 'dense':[keys[i] for i in rng.sample(range(len(keys)),len(keys)//2)],
}
for workload,changed in schedules.items():
 states=[base]
 for page in range(1,7):
  obj=states[-1]['objects'].copy()
  for j,key in enumerate(changed):
   if (j+page)%19==0:obj.pop(key,None)
   else:obj[key]=values[(j*527+page*811)%len(values)]
  states.append(dict(base,objects=obj,cursor='page%d'%page,through=page))
 full=sum(len(enc(st)) for st in states[1:])
 for count in (16,64,256,1024):
  bounds=[keys[i*len(keys)//count] for i in range(1,count)]
  def split(st):
   buckets=[{} for _ in range(count)]
   for key,value in st['objects'].items():
    n=bisect.bisect_right(bounds,key)
    buckets[n][key]=value
   blobs={h(b):b for b in map(enc,buckets)}
   manifest=dict(st);manifest.pop('objects')
   manifest['shards']=[h(enc(b)) for b in buckets];manifest['boundaries']=bounds
   return enc(manifest),blobs
  def rebuild(manifest,blobs):
   state=json.loads(manifest);out={}; assert state.pop('boundaries')==bounds
   for k in state.pop('shards'):
    assert h(blobs[k])==k
    for name,e in json.loads(blobs[k]).items():
     assert name not in out;out[name]=e
   state['objects']=out
   return state
  old,blobs=split(base);allblobs=dict(blobs);initial=len(old)+sum(map(len,blobs.values()))
  manifests=[old];wire=0;writes=0;currentread=0
  for st in states[1:]:
   m,b=split(st)
   novel={k:v for k,v in b.items() if k not in allblobs}
   wire+=len(m)+sum(map(len,novel.values()));writes+=1+len(novel)
   allblobs.update(novel);manifests.append(m)
   assert rebuild(m,allblobs)==st and rebuild(old,allblobs)==base
   currentread=len(m)+sum(map(len,b.values()))
  assert rebuild(manifests[-1],allblobs)==states[-1]
  print('range',workload,count,'full',full,'delta',wire,'write_count',writes,'initial',initial,'final_unique_read',currentread,'retained_unique_payload',sum(map(len,allblobs.values())),'manifest',len(manifests[-1]))
