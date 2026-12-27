import sys,pathlib,json,hashlib,struct,zlib,collections,random,bisect
w=pathlib.Path(sys.argv[1]);sys.path.insert(0,str(w/'studies/2374'))
from reference import c,dc,vi,uv,lines,sha
raw=(w/'studies/2329/large-events.jsonl').read_bytes();source=pathlib.Path('/tmp/zs-base231/zeros3.go').read_bytes()
assert sha(raw)==json.loads((w/'studies/2329/large-manifest.json').read_text())['events_sha256']
assert sha(source)=='83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d'
def takevar(b,i):
 v=s=0
 while True:
  x=b[i];i+=1;v|=(x&127)<<s
  if x<128:return v,i
  s+=7
def packentry(k,v):return vi(len(k))+k+vi(len(v))+v
def zig(x):return vi((x<<1)^(x>>63))
def decodeentry(b):
 i=0;out=[]
 while i<len(b):
  n,i=takevar(b,i);k=b[i:i+n];i+=n;n,i=takevar(b,i);v=b[i:i+n];i+=n;out.append((k,v))
 assert i==len(b);return out
def capture(expanded):
 latest={};seen=set();pos=0;ls=lines(raw);out=[]
 for n,line in enumerate(ls):
  row=json.loads(line);id=row['id'];key=row['key'].encode();t=int(row['t'])*1000000;dele=row['op']=='delete'
  if id not in seen:
   seen.add(id);prior=latest.get(key)
   if prior is None or (t,pos)>(prior[0],prior[1]):
    value=line[:-1]
    if expanded:
     j=int.from_bytes(hashlib.sha256(value).digest()[:8],'little')%(len(source)-4096);value=source[j:j+4096]
    # Delete still retains ordinary byte value in reference; projection does not reinterpret it.
    latest[key]=(t,pos,bytes([dele])+vi(pos)+zig(t),value)
  pos+=len(line)
  if n+1 in (len(ls)//2,len(ls)):out.append([(b'k'+k,v[2],v[3]) for k,v in sorted(latest.items())])
 return out
def run(rows,cap):
 blocks=[];pending=[];used=0
 for k,m,v in rows:
  n=len(packentry(k,m+v))
  if pending and used+n>cap:blocks.append(pending);pending=[];used=0
  pending.append((k,m,v));used+=n
 if pending:blocks.append(pending)
 store=collections.Counter();payload=[];index=[];proof=hashlib.sha256();full=hashlib.sha256()
 for part in blocks:
  ordinary=b''.join(packentry(k,m+v) for k,m,v in part)
  meta=b''.join(packentry(k,m+vi(len(v))) for k,m,v in part)
  data=b''.join(v for k,m,v in part);ost,mt,dt=map(c,(ordinary,meta,data))
  # Full serialized frame directory: compressed lengths and SHA-256 of full uncompressed logical components.
  od=vi(len(ost))+hashlib.sha256(ordinary).digest()
  sd=vi(len(mt))+vi(len(dt))+hashlib.sha256(meta).digest()+hashlib.sha256(data).digest()
  bo=dc(ost);bm=dc(mt);bv=dc(dt);assert bo==ordinary and bm==meta and bv==data
  p=0;restored=[]
  for k,x in decodeentry(bm):
   off=1;_,off=takevar(x,off);_,off=takevar(x,off);l,end=takevar(x,off);assert end==len(x);restored.append((k,x[:off]+bv[p:p+l]));p+=l
  assert p==len(bv) and restored==decodeentry(bo)
  full.update(bo);index.append(part[0][0]);payload.append((part,ost,mt,dt,od,sd))
  store.update(dict(ordinary=len(ost)+len(od),split=len(mt)+len(dt)+len(sd),meta=len(mt),value=len(dt),ordinary_directory=len(od),split_directory=len(sd)))
 # Common first-key directory is exact; include its compressed byte count in both.
 idir=c(b''.join(vi(len(k))+k for k in index))
 for k in ('ordinary','split'):store[k]+=len(idir)+16
 r=random.Random(2381);cost=collections.Counter();nq=collections.Counter()
 def query(keys,fullval):
  wanted=set(keys);got=[];oc=sc=len(idir)+16
  selected={bisect.bisect_right(index,k)-1 for k in keys};selected.discard(-1)
  for i in sorted(selected):
   part,ob,mb,db,od,sd=payload[i];oc+=len(ob)+len(od);sc+=len(mb)+len(sd)+(len(db) if fullval else 0)
   orig=decodeentry(dc(ob)); metas=decodeentry(dc(mb));vals=dc(db) if fullval else None;at=0
   for (k,v),(kk,x) in zip(orig,metas):
    assert k==kk;off=1;_,off=takevar(x,off);_,off=takevar(x,off);n,end=takevar(x,off);assert end==len(x);assert v[:off]==x[:off] and len(v)-off==n
    if k in wanted:
     if fullval:assert vals[at:at+n]==v[off:]
     got.append((k,v if fullval else x[:off]))
    at+=n
  expected=[(k,m+v if fullval else m) for k,m,v in rows if k in wanted];assert got==expected
  proof.update(b''.join(packentry(k,v) for k,v in got));return oc,sc
 for n in (1,8,64,len(rows)):
  for _ in range(1 if n==len(rows) else 16):
   keys=[x[0] for x in r.sample(rows,n)]
   for fullval in (False,True):
    oc,sc=query(keys,fullval);k=str(n)+'_'+('full' if fullval else 'metadata');nq[k]+=1;cost[k+'_ordinary']+=oc;cost[k+'_split']+=sc
 return dict(rows=len(rows),blocks=len(blocks),cap=cap,store=dict(store),mean_read={k:round(v/nq[k.rsplit('_',1)[0]],2) for k,v in cost.items()},full_sha256=full.hexdigest(),queries_sha256=proof.hexdigest())
results=[]
for expanded in (False,True):
 for gen,rows in enumerate(capture(expanded),1):
  for cap in (8192,65536):
   z=run(rows,cap);z.update(expanded=expanded,generation=gen,source_sha256=sha(raw),owner_sha256=sha(source));results.append(z)
print(json.dumps(results,sort_keys=True,indent=2))
