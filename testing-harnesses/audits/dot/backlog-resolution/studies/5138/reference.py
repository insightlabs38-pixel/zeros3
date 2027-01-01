"""Real compound ordered keys: rank vs frozen and adaptively split range shards."""
import gzip,json,struct,hashlib,zlib,pathlib,random,bisect,time,collections
R=pathlib.Path(__file__).resolve().parents[2]
def source(fam,rel):
 p=R/rel
 with gzip.open(p,'rt') as f:
  for line in f:
   x=json.loads(line)
   if fam==0:x=json.loads(x['value'])
   project=x['project'].encode();assert b'\0' not in project
   k=project+b'\0'+bytes([fam])+bytes.fromhex(x['id'])
   # exact value for this layout study; compare source stats separately
   yield k,(x['v'],x['t'],x['project'])
a=dict(source(0,'fixtures/sqlite5003/base.jsonl.gz'));b=dict(source(1,'fixtures/pypi4979/events.jsonl.gz'))
assert len(a)==16000 and len(b)==21559 and not set(a)&set(b)
def wire(rows):
 return b''.join(struct.pack('<H',len(k))+k+struct.pack('<Qq',v,t) for k,(v,t,_) in rows)
def read(p):
 j=0;out=[]
 while j<len(p):
  n=struct.unpack_from('<H',p,j)[0];j+=2;assert n>0 and j+n+16<=len(p);k=p[j:j+n];j+=n;v,t=struct.unpack_from('<Qq',p,j);j+=16;out.append((k,v,t))
 assert j==len(p);return out
def init_bound(d,w):
 k=sorted(d);return [k[i] for i in range(w,len(k),w)]
def assign(d,br):
 keys=sorted(d);at=[0]+[bisect.bisect_left(keys,k) for k in br]+[len(keys)]
 return [keys[a:b] for a,b in zip(at,at[1:])]
def adapt(d,br,w,merge):
 # Preserve all boundaries except where size violates explicit split/merge policy.
 keys=sorted(d);new=list(br)
 while True:
  gs=assign(d,new);changed=False
  for i,g in enumerate(gs):
   if len(g)>w*2:
    new.insert(i,g[len(g)//2]);changed=True;break
  if not changed:break
 if merge:
  while True:
   gs=assign(d,new);changed=False
   for i in range(len(gs)-1):
    if len(gs[i])+len(gs[i+1])<=w//2:
     del new[i];changed=True;break
   if not changed:break
 return new
def obj(d,br):
 gs=assign(d,br);out={};rec=[]
 for i,g in enumerate(gs):
  if not g:continue
  rows=[(k,d[k]) for k in g];raw=wire(rows);z=zlib.compress(raw,3);h=hashlib.sha256(z).hexdigest();got=read(zlib.decompress(z));assert got==[(k,x[0],x[1]) for k,x in rows];rec+=got;out[i]=(h,len(z),len(g),z)
 assert rec==[(k,v,t) for k,(v,t,p) in sorted(d.items())]
 return gs,out
states={};d=a.copy();keys_b=list(b);rng=random.Random(5138)
for ph in range(5):
 if ph==1:
  for k in keys_b[:512]:d[k]=b[k]
 if ph==2:
  for k in keys_b[512:]:d[k]=b[k]
 if ph==3:
  hot=collections.Counter(x[2] for x in d.values()).most_common(1)[0][0]
  remove=[k for k,x in sorted(d.items()) if x[2]==hot][::2]
  for k in remove:del d[k]
 if ph==4:
  for k in remove[::2]:d[k]=(a|b)[k]
 keys=sorted(d);queries=rng.sample(keys,min(256,len(keys)))+[b'\xff',b'\x00']
 projects=sorted({x[2] for x in d.values()})
 for w in [512,2048]:
  for mode in ['rank','frozen','split','splitmerge']:
   begin=time.perf_counter();br,old=states.get((w,mode),(init_bound(a,w),set()))
   if mode=='rank':br=init_bound(d,w)
   elif mode.startswith('split'):br=adapt(d,br,w,mode=='splitmerge')
   gs,out=obj(d,br)
   one_bytes=0
   for key in queries:
    idx=bisect.bisect_right(br,key)
    if idx not in out:assert key not in d;continue
    _,n,_,z=out[idx];one_bytes+=n;v={k:(x,t) for k,x,t in read(zlib.decompress(z))}
    assert v.get(key)==(d[key][:2] if key in d else None)
   # actual whole-prefix query on a real project, exact covered range, no false omission.
   prefix_bytes=0
   for project in projects:
    lo=project.encode()+b'\0';hi=project.encode()+b'\1'
    ia=bisect.bisect_right(br,lo);ib=bisect.bisect_left(br,hi);got=[]
    for i in range(ia,ib+1):
     if i not in out:continue
     _,n,_,z=out[i];prefix_bytes+=n
     got.extend((k,x,t) for k,x,t in read(zlib.decompress(z)) if lo<=k<hi)
    assert got==[(k,x,t) for k,(x,t,_) in sorted(d.items()) if lo<=k<hi]
   h={v[0] for v in out.values()};new=sum(v[1] for v in out.values() if v[0] not in old)
   states[w,mode]=(br,old|h)
   print(json.dumps(dict(phase=ph,width=w,mode=mode,rows=len(d),boundaries=len(br),nonempty_groups=len(out),empty_groups=len(gs)-len(out),min_occupancy=min(v[2] for v in out.values()),max_occupancy=max(v[2] for v in out.values()),live_bytes=sum(v[1] for v in out.values()),new_bytes=new,point_isolated_bytes=one_bytes,prefix_isolated_bytes=prefix_bytes,boundary_bytes=sum(map(len,br)),wall_s=time.perf_counter()-begin)),flush=True)
