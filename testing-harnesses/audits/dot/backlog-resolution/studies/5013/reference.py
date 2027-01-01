"""Persistent exact ordered compressed radix update model against 5009 actual path corpus."""
import hashlib,json,pathlib,struct,sys,time,statistics,random,collections
root=pathlib.Path(sys.argv[1]);oracle={x['label']:x for x in map(json.loads,open(sys.argv[2])) if x.get('mode')=='radix'}
def sha(b):return hashlib.sha256(b).digest()
class Node:
 __slots__=('prefix','key','val','kids','wire','digest')
 def __init__(self,key=None,val=None,prefix=None,kids=None):
  self.key=key;self.val=val;self.kids=kids
  if key is not None:
   self.prefix=key.hex();self.wire=b'L2'+struct.pack('<H',len(key))+key+val
  else:
   self.prefix=prefix;self.wire=b'R2'+struct.pack('<HB',len(prefix),len(kids))+prefix.encode()+b''.join(bytes([int(g,16)])+x.digest for g,x in sorted(kids.items()))
  self.digest=sha(self.wire)
class Trie:
 def __init__(self):self.root=None;self.all={};self.staged={};self.count=0;self.charge=0
 def node(self,*args,**kwargs):
  n=Node(*args,**kwargs);self.count+=1;self.charge+=len(n.wire)
  old=self.all.get(n.digest) or self.staged.get(n.digest)
  if old is not None:assert old.wire==n.wire;return old
  self.staged[n.digest]=n;return n
 def edit(self,n,k,v):
  p=k.hex()
  if n is None:return None if v is None else self.node(key=k,val=v)
  if n.key==k:
   if v is None:return None
   if n.val==v:return n
   return self.node(key=k,val=v)
  start=0
  while start<min(len(n.prefix),len(p)) and n.prefix[start]==p[start]:start+=1
  if start<len(n.prefix):
   if v is None:return n
   assert start<len(p)
   a=n.prefix[start];b=p[start];assert a!=b
   return self.node(prefix=p[:start],kids={a:n,b:self.node(key=k,val=v)})
  assert n.key is None and len(p)>start
  g=p[start];old=n.kids.get(g);new=self.edit(old,k,v)
  if old is new:return n
  kids=dict(n.kids)
  if new is None:kids.pop(g,None)
  else:kids[g]=new
  if len(kids)==1:return next(iter(kids.values()))
  if not kids:return None
  return self.node(prefix=n.prefix,kids=kids)
 def finish(self):
  # Old graph nodes were already validated and are immutable in this model.
  # Only newly reachable stage closure needs publishing; separate full check below.
  reached={}
  def visit(n):
   if n is None or n.digest in reached or n.digest in self.all:return
   assert self.staged.get(n.digest) is n
   reached[n.digest]=n;assert sha(n.wire)==n.digest
   if n.kids:
    assert len(n.kids)>=2
    for g,k in n.kids.items():assert k.prefix.startswith(n.prefix+g);visit(k)
  visit(self.root)
  fresh=set(reached);new_bytes=sum(len(reached[h].wire) for h in fresh)
  discarded=set(self.staged)-fresh;discarded_bytes=sum(len(self.staged[h].wire) for h in discarded)
  self.all.update(reached);self.staged={}
  return reached,len(fresh),new_bytes,len(discarded),discarded_bytes
 def full_reach(self):
  seen={}
  def visit(n):
   if n is None or n.digest in seen:return
   assert self.all[n.digest] is n and sha(n.wire)==n.digest
   seen[n.digest]=n
   if n.kids:
    assert len(n.kids)>=2
    for g,k in n.kids.items():assert k.prefix.startswith(n.prefix+g);visit(k)
  visit(self.root);return seen
 def build(self,rows):
  a=[(k,k.hex(),sha(v)) for k,v in sorted(rows.items())]
  def rec(arr,at):
   if len(arr)==1:return self.node(key=arr[0][0],val=arr[0][2])
   low,high=arr[0][1],arr[-1][1];j=at
   while low[j]==high[j]:j+=1
   groups=collections.defaultdict(list)
   for x in arr:groups[x[1][j]].append(x)
   return self.node(prefix=low[:j],kids={g:rec(rs,j+1) for g,rs in groups.items()})
  self.root=rec(a,0)
 def batch(self,n,ops):
  # ops sorted by full key; values already hashed; None denotes delete.
  if not ops:return n
  if n is None:
   live=[(k,k.hex(),v) for k,v in ops if v is not None]
   def construct(a,at):
    if not a:return None
    if len(a)==1:return self.node(key=a[0][0],val=a[0][2])
    low,high=a[0][1],a[-1][1];j=at
    while low[j]==high[j]:j+=1
    groups=collections.defaultdict(list)
    for x in a:groups[x[1][j]].append(x)
    return self.node(prefix=low[:j],kids={g:construct(rs,j+1) for g,rs in groups.items()})
   return construct(live,0)
  # Outside old prefix, deletes are no-ops. Some puts can introduce a shorter
  # shared path; group existing subtree as one child and recurse only touched groups.
  filtered=[(k,v) for k,v in ops if v is not None or k.hex().startswith(n.prefix)]
  if not filtered:return n
  shared=n.prefix
  for k,v in filtered:
   if v is None:continue
   p=k.hex();i=0
   while i<min(len(shared),len(p)) and shared[i]==p[i]:i+=1
   shared=shared[:i]
  if len(shared)<len(n.prefix):
   at=len(shared);old_edge=n.prefix[at];groups=collections.defaultdict(list)
   for k,v in filtered:groups[k.hex()[at]].append((k,v))
   kids={old_edge:self.batch(n,groups.pop(old_edge,[]))}
   for g,rs in groups.items():kids[g]=self.batch(None,rs)
  elif n.key is not None:
   assert len(filtered)==1 and filtered[0][0]==n.key
   k,v=filtered[0]
   if v is None:return None
   if v==n.val:return n
   return self.node(key=k,val=v)
  else:
   at=len(n.prefix);shared=n.prefix;groups=collections.defaultdict(list)
   for k,v in filtered:groups[k.hex()[at]].append((k,v))
   kids=dict(n.kids)
   for g,rs in groups.items():kids[g]=self.batch(kids.get(g),rs)
   if all(kids.get(g) is x for g,x in n.kids.items()) and all(x is None or g in n.kids for g,x in kids.items()):return n
  kids={g:x for g,x in kids.items() if x is not None}
  if len(kids)==1:return next(iter(kids.values()))
  if not kids:return None
  return self.node(prefix=shared,kids=kids)
 def apply(self,ops):
  self.count=0;self.charge=0
  # Caller has unique keys. Sorting erases arbitrary arrival order.
  ops=sorted((k,None if v is None else sha(v)) for k,v in ops)
  assert len({k for k,v in ops})==len(ops)
  self.root=self.batch(self.root,ops)
  return self.count,self.charge
allrows=[]
for p in sorted(root.rglob('*')):
 if p.is_file() and not p.is_symlink():
  k=p.relative_to(root).as_posix().encode()+b'\0';b=p.read_bytes()
  v=json.dumps(dict(size=len(b),sha256=hashlib.sha256(b).hexdigest()),sort_keys=True,separators=(',',':')).encode();allrows.append((k,v))
assert len(allrows)==12017
source=hashlib.sha256()
for k,v in allrows:source.update(struct.pack('<I',len(k))+k+v)
assert source.hexdigest()=='df743cf5227fda6e73dbaaf62c55703f285a0bcd6392b69bc9ef3448934cfc40'
base=dict(allrows[:8000]);rows=base.copy();batches={};states={'base':base}
for label in ('scatter32','dense32','mixed512','revert'):
 old=rows.copy()
 if label=='revert':rows=base.copy()
 else:
  count=512 if label=='mixed512' else 32
  for i in range(count):
   j=(i*7919+211)%8000 if label!='dense32' else 2000+i;k,_=allrows[j]
   if i%7==0:rows.pop(k,None)
   else:rows[k]=allrows[8000+(i*17)%(len(allrows)-8000)][1]
   if label=='mixed512' and i%8==0:
    k,v=allrows[8000+i%(len(allrows)-8000)];rows[k]=v
 batches[label]=[(k,rows.get(k)) for k in sorted(set(rows)|set(old)) if rows.get(k)!=old.get(k)];states[label]=rows.copy()
def check(t,reached,label):
 x=oracle[label]
 assert t.root.digest.hex()==x['root'] and len(reached)==x['nodes'] and sum(len(n.wire) for n in reached.values())==x['current_bytes']
 assert len(t.all)==x['all_retained_nodes'] and sum(len(n.wire) for n in t.all.values())==x['all_retained_bytes']
stats=collections.defaultdict(list);receipts={}
for rep in range(5):
 t=Trie();t.build(base);r,*_=t.finish();check(t,t.full_reach(),'base')
 for label in batches:
  ops=batches[label].copy();random.Random(49591+rep).shuffle(ops)
  start=time.perf_counter_ns();count,encoded=t.apply(ops);r,new,nb,disc,db=t.finish();elapsed=time.perf_counter_ns()-start;vstart=time.perf_counter_ns();current=t.full_reach();verify=time.perf_counter_ns()-vstart;check(t,current,label)
  assert nb==oracle[label]['new_ever_bytes']
  full=Trie();start=time.perf_counter_ns();full.build(states[label]);rr,*_=full.finish();whole=time.perf_counter_ns()-start
  assert full.root.digest==t.root.digest and set(rr)==set(current)
  stats[label].append((elapsed,whole,encoded,db,count,disc,verify))
  if rep==0:receipts[label]=dict(label=label,ops=len(ops),new_nodes=new,new_ever_bytes=nb,root=t.root.digest.hex(),exact=True)
for label,v in stats.items():
 x=receipts[label];x.update(incremental_median_ns=int(statistics.median(a[0] for a in v)),full_median_ns=int(statistics.median(a[1] for a in v)),encoded_median_bytes=int(statistics.median(a[2] for a in v)),discarded_intermediate_median_bytes=int(statistics.median(a[3] for a in v)),encoded_median_nodes=int(statistics.median(a[4] for a in v)),discarded_intermediate_median_nodes=int(statistics.median(a[5] for a in v)),rotations=5,independent_full_verify_median_ns=int(statistics.median(a[6] for a in v)))
 print(json.dumps(x,sort_keys=True),flush=True)
