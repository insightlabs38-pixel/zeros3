import hashlib,sqlite3,sys,random,math
from collections import defaultdict
c=sqlite3.connect('file:'+sys.argv[1]+'?mode=ro',uri=True)
blocks={};members=defaultdict(set);order=[];raw=rows=0
for pair,rev,path,sha,body in c.execute('select pair,rev,path,digest,body from sources order by pair,rev,path'):
 assert hashlib.sha256(body).hexdigest()==sha, (pair,rev,path)
 rows+=1;raw+=len(body)
 for at in range(0,len(body),65536):
  b=body[at:at+65536];h=hashlib.sha256(b).hexdigest()
  if h in blocks:assert blocks[h]==b
  else:blocks[h]=b;order.append(h)
  members[pair,rev].add(h)
parent=set().union(*(x for (p,r),x in members.items() if r=='parent'))
target=set().union(*(x for (p,r),x in members.items() if r=='target'))
dead=parent-target
# Carrier geometry is a reference sorted by actual first-seen identity, not native pack placement.
carriers=[set(order[i:i+32]) for i in range(0,len(order),32)]
repack=set().union(*(g for g in carriers if g&dead))
allids=set(blocks)
def cost(s):return sum(len(blocks[h]) for h in s)
# Each task has disjoint immutable units; group granularity reflects required simultaneous data.
def groups(ids,unit):
 ids=sorted(ids)
 return [frozenset(ids[i:i+unit]) for i in range(0,len(ids),unit)]
rng=random.Random(2264)
urgent=set(rng.sample(sorted(target),min(25,len(target))))
def workload(kind,horizon):
 if kind=='mixed':
  return [('scrub',0,horizon-1,groups(allids,1)),('retained-proof',horizon//4,horizon-1,groups(target,1)),('repack-candidate',horizon//4,3*horizon//4,groups(repack,8)),('old-root-offload',horizon//3,horizon-1,groups(parent,4)),('urgent',horizon//2,horizon//2,groups(urgent,1))]
 if kind=='disjoint':
  sp=sorted(allids);n=len(sp)//3
  return [('scrub-a',0,horizon-1,groups(set(sp[:n]),1)),('proof-b',horizon//4,horizon-1,groups(set(sp[n:2*n]),1)),('offload-c',horizon//3,horizon-1,groups(set(sp[2*n:]),4))]
 if kind=='no-slack':
  return [('scrub',0,0,groups(allids,1)),('proof',1,1,groups(target,1)),('repack',2,2,groups(repack,8)),('offload',3,3,groups(parent,4))]
 raise ValueError(kind)
def plan(spec,horizon,cap,smart):
 todo={n:list(g) for n,r,d,g in spec};expected={n:set().union(*g) if g else set() for n,r,d,g in spec};done=defaultdict(set)
 imperative=sum(cost(g) for n,r,d,gs in spec for g in gs)
 effective=fallback=peak=0;over=[];urgent_late=False
 for t in range(horizon):
  union=set();active=[(n,r,d) for n,r,d,g in spec if r<=t<=d]
  active.sort(key=lambda x:(x[2],x[0]))
  def consume(n,g):
   assert not (done[n]&g)
   for h in g:assert hashlib.sha256(blocks[h]).hexdigest()==h
   done[n].update(g);todo[n].remove(g);union.update(g)
  for n,r,d in active:
   remaining=len(todo[n]);slots=d-t+1
   count=math.ceil(remaining/slots)
   rate=math.ceil(sum(cost(g) for g in todo[n])/slots)
   chosen=progress=0
   # Use real byte-weighted progress as well as group count, so tiny
   # marginal groups cannot postpone all larger work indefinitely.
   while chosen<count or smart and progress<rate:
    if not todo[n]:break
    available=cap-cost(union)
    if smart:
     eligible=[g for g in todo[n] if cost(g-union)<=available]
     if not eligible:break
     # Prioritize actual overlap, then potential other active-task overlap;
     # absent any overlap retain normal ordinal order.
     other=set().union(*(set().union(*todo[x]) if todo[x] else set() for x,_,_ in active if x!=n)) if len(active)>1 else set()
     if not any(g&(union|other) for g in eligible):
      g=eligible[0]
     else:
      g=min(eligible,key=lambda q:(cost(q-union)/max(1,cost(q)), -cost(q&other), -cost(q), tuple(sorted(q))))
    else:
     g=todo[n][0]
     if cost(g-union)>available:break
    chosen+=1;progress+=cost(g);consume(n,g)
  if smart:
   # Dispatch any already-covered obligation without additional IO.
   for n,r,d in active:
    for g in todo[n][:]:
     if g<=union:consume(n,g)
  effective+=cost(union);peak=max(peak,cost(union))
  for n,r,d in active:
   if d==t and todo[n]:
    over.append((n,t,len(todo[n])))
    if n=='urgent':urgent_late=True
    # Imperative fallback still executes exact obligations, its separate bytes are charged.
    for g in todo[n][:]:
     assert not(done[n]&g)
     for h in g:assert hashlib.sha256(blocks[h]).hexdigest()==h
     done[n].update(g);fallback+=cost(g);todo[n].remove(g)
 assert all(not v for v in todo.values())
 assert all(done[n]==s for n,s in expected.items())
 return dict(imperative=imperative,within_round=effective,charged=effective+fallback,fallback=fallback,overloads=over,peak=peak,urgent_overload=urgent_late)
print('actual source rows',rows,'logical',raw,'unique',len(blocks),'unique bytes',cost(allids),'parent',cost(parent),'target',cost(target),'dead',cost(dead),'repack',cost(repack))
for kind in ('mixed','disjoint','no-slack'):
 for h in (4,8,16):
  spec=workload(kind,h)
  for cap in (cost(allids),max(1,cost(allids)//(h//2)),max(1,cost(allids)//(h*2))):
   a=plan(spec,h,cap,False);b=plan(spec,h,cap,True)
   print(kind,'horizon',h,'cap',cap,'ordered',a,'overlap',b)
