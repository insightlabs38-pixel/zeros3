"""Independent exact incremental fixed-depth group commitment for actual record snapshots."""
import collections,gzip,hashlib,json,pathlib,random,statistics,struct,sys,time
root=pathlib.Path(sys.argv[1]);oracle={x['label']:x for x in map(json.loads,open(sys.argv[2])) if x['mode']=='group3'}
def sha(b):return hashlib.sha256(b).digest()
ZERO=b'\0'*32
class Sidecar:
 def __init__(self,depth=3):self.depth=depth;self.rows={};self.groups={};self.height={};self.nodes={};self.root=ZERO
 def put(self,b,kids,work):
  h=sha(b);old=self.nodes.setdefault(h,(b,tuple(kids)));assert old==(b,tuple(kids));work[0]+=1;work[1]+=len(b);return h
 def apply(self,ops):
  dirty=set();work=[0,0]
  for k,v in ops:
   p=k.hex()[:self.depth];old=self.rows.get(k)
   if v==old:continue
   g=self.groups.setdefault(p,{})
   if v is None:
    del self.rows[k];del g[k]
   else:
    h=sha(v);self.rows[k]=v;g[k]=h
   dirty.add(p)
  for p in sorted(dirty):
   g=self.groups[p]
   if not g:
    self.height.pop(p,None);self.groups.pop(p,None);continue
   b=b'G1'+bytes([self.depth])+p.encode()+struct.pack('<I',len(g))+b''.join(k+v for k,v in sorted(g.items()))
   self.height[p]=self.put(b,[],work)
  level=dirty
  for at in range(self.depth-1,-1,-1):
   level={p[:at] for p in level}
   for p in sorted(level):
    kids=[(g,self.height[p+g]) for g in '0123456789abcdef' if p+g in self.height]
    if not kids:self.height.pop(p,None);continue
    b=b'P1'+bytes([at,len(kids)])+p.encode()+b''.join(bytes([int(g,16)])+h for g,h in kids)
    self.height[p]=self.put(b,[h for g,h in kids],work)
  self.root=self.height.get('',ZERO);return work
 def verify(self):
  seen=set()
  def walk(h):
   if h==ZERO or h in seen:return
   b,kids=self.nodes[h];assert sha(b)==h;seen.add(h)
   for k in kids:walk(k)
  walk(self.root)
  assert seen==set(self.height.values())
  return len(seen),sum(len(self.nodes[h][0]) for h in seen)
 def logical(self):
  h=hashlib.sha256(b'ZeroS3 sqlite logical rows reference v1\0')
  for k,v in sorted(self.rows.items()):h.update(k);h.update(struct.pack('<Q',len(v)));h.update(v)
  return h.hexdigest()
batch={}
labels=['base','interleaved','settled','epoch9','epoch10','epoch11']
for label in labels:
 batch[label]=[(bytes.fromhex(x['key']),x['value'].encode() if x['value'] is not None else None) for x in map(json.loads,gzip.open(root/(label+'.jsonl.gz'),'rt'))]
timings=collections.defaultdict(list);work={}
for rep in range(5):
 s=Sidecar();history={}
 for label in labels:
  ops=batch[label].copy();random.Random(7919+rep).shuffle(ops)
  before=set(s.nodes);start=time.perf_counter_ns();a=s.apply(ops);inc=time.perf_counter_ns()-start
  assert s.root.hex()==oracle[label]['root'] and s.logical()==oracle[label]['logicalSHA']
  n,b=s.verify();assert n==oracle[label]['nodes'] and b==oracle[label]['current_bytes'];assert len(s.nodes)==oracle[label]['all_retained_nodes']
  assert sum(len(x[0]) for x in s.nodes.values())==oracle[label]['all_retained_bytes']
  full=Sidecar();start=time.perf_counter_ns();fa=full.apply(list(s.rows.items()));fb=time.perf_counter_ns()-start
  assert full.root==s.root and set(full.nodes)==set(s.height.values())
  history[label]=s.root
  for h in history.values():assert h in s.nodes
  timings[label].append((inc,fb))
  if rep==0:work[label]=dict(label=label,ops=len(ops),dirty_nodes=a[0],encoded_bytes=a[1],new_nodes=len(set(s.nodes)-before),new_ever_bytes=sum(len(s.nodes[h][0]) for h in set(s.nodes)-before),full_nodes=fa[0],full_encoded=fa[1],root=s.root.hex(),exact=True)
 for label,h in history.items():assert h.hex()==oracle[label]['root']
for label in labels:
 x=work[label];x.update(incremental_median_ns=int(statistics.median(v[0] for v in timings[label])),full_median_ns=int(statistics.median(v[1] for v in timings[label])),rotations=5)
 print(json.dumps(x,sort_keys=True),flush=True)
