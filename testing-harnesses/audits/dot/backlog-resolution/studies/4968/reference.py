"""DF237 IDEAS: exact live-run compaction geometry on two public annotations.
No native CAS disk or latency claim. Byte-level item union and canonical page identity.
"""
import hashlib,json,sys,pathlib,random,collections
D=pathlib.Path(sys.argv[1])
def sha(b):return hashlib.sha256(b).hexdigest()
def fnv(b):
 h=14695981039346656037
 for c in b:h=((h^c)*1099511628211)&((1<<64)-1)
 return h
def records(b):
 off=0;out=[]
 for line in b.splitlines(keepends=True):
  f=line.split(b'\t')
  if len(f)<3:raise ValueError(line[:100])
  out.append((f[0],int(f[1]),int(f[2]),off,line));off+=len(line)
 assert off==len(b)
 assert all(a[0]!=z[0] or a[1]<=z[1] for a,z in zip(out,out[1:]))
 return out
def pages(rs):
 out=[];p=[];n=0
 def close():
  nonlocal p,n
  if p:out.append((p[0][0],p[0][1],p[-1][1],max(x[2] for x in p),len(p),n,sha(b''.join(x[4] for x in p)),p));p=[];n=0
 for r in rs:
  if p and r[0]!=p[-1][0]:close()
  p.append(r); n+=len(r[4])
  if fnv(r[4])%65536<len(r[4]) or n>=1048576 or len(p)>=8192:close()
 close();return out
def runs(rs):
 out=[]
 for r in rs:
  a=r[3];n=len(r[4])
  if out and out[-1][0]+out[-1][1]==a:out[-1]=(out[-1][0],out[-1][1]+n)
  else:out.append((a,n))
 return out
def compact(b,ps,target):
 groups=[];cur=[];n=0
 for p in ps:
  if cur and n+p[5]>target:groups.append(cur);cur=[];n=0
  cur.append(p);n+=p[5]
 if cur:groups.append(cur)
 out=[];digs=set();extent=0
 for g in groups:
  rr=runs([r for p in g for r in p[-1]])
  bb=b''.join(b[x:x+n] for x,n in rr); assert len(bb)==sum(p[5] for p in g)
  at=0
  for p in g:
   data=bb[at:at+p[5]];assert sha(data)==p[6];at+=p[5]
  digs.add(sha(bb));extent+=len(rr);out.append(bb)
 assert pages(records(b''.join(out))) and [p[:-1] for p in pages(records(b''.join(out)))]==[p[:-1] for p in ps]
 return {'items':len(groups),'range_count':extent,'total_bytes':sum(map(len,out)),'unique_items':len(digs)}
for f in sorted(D.glob('*.bed')):
 b=f.read_bytes();r=records(b);p=pages(r);n=len(r)
 for strategy in ('none','scatter','dense','contig'):
  for fraction in (0.01,0.1,0.5) if strategy!='none' else (0,):
   k=int(n*fraction);rng=random.Random(4968)
   if strategy=='scatter':drop=set(rng.sample(range(n),k))
   elif strategy=='dense':drop=set(range(n//4,n//4+k))
   elif strategy=='contig':
    by=collections.Counter(x[0] for x in r)
    order=sorted(by,key=lambda x:(-by[x],x));chosen=set()
    for c in order:
     if sum(by[z] for z in chosen)>=k:break
     chosen.add(c)
    drop={i for i,x in enumerate(r) if x[0] in chosen}
   else:drop=set()
   live=[x for i,x in enumerate(r) if i not in drop]
   if not live:continue
   ps=pages(live);rr=runs(live)
   row={'file':f.name,'input_sha256':sha(b),'records':n,'pages_before':len(p),'removed':len(drop),'strategy':strategy,'requested_fraction':fraction,'pages_after':len(ps),'item_before':len(b),'export_bytes':sum(x[5] for x in ps),'live_runs':len(rr),'page_runs_before_compact':sum(len(runs(x[-1])) for x in ps),'root_export_sha256':sha(b''.join(x[4] for x in live))}
   for target in (1<<20,4<<20,16<<20):row[str(target)]=compact(b,ps,target)
   print(json.dumps(row,sort_keys=True),flush=True)
