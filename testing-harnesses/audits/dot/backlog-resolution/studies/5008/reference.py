"""Canonical ordered content commitment sidecar for actual SQLite-derived record cuts.
Full rebuild model, actual per-node bytes and exact hash reuse, no native CPU or security protocol claim.
"""
import collections,gzip,hashlib,json,pathlib,struct,sys,time
root=pathlib.Path(sys.argv[1]);oracle={x['label']:x for x in map(json.loads,open(sys.argv[2])) if x['page']==4096 and x['pinned']}
def sha(b):return hashlib.sha256(b).digest()
def rootdigest(rows):
 h=hashlib.sha256(b'ZeroS3 sqlite logical rows reference v1\0')
 for k,v in sorted(rows.items()):h.update(k);h.update(len(v).to_bytes(8,'little'));h.update(v)
 return h.hexdigest()
ZERO=b'\0'*32
class Model:
 def __init__(self):self.nodes={};self.paths={};self.depths={}
 def put(self,b,kids=()):
  h=sha(b);old=self.nodes.setdefault(h,(b,kids));assert old==(b,kids);return h
 def verify(self,root):
  seen=set()
  def walk(h):
   if h==ZERO:return
   if h in seen:return
   b,kids=self.nodes[h];assert sha(b)==h;seen.add(h)
   for k in kids:walk(k)
  walk(root);assert seen==set(self.nodes)
 def bytes(self):return sum(len(b) for b,k in self.nodes.values())
def treap(rows):
 t=Model();arr=[(k,sha(v),sha(b'priority-v1\0'+k)) for k,v in sorted(rows.items())]
 left=[-1]*len(arr);right=[-1]*len(arr);stack=[]
 for i,(k,v,p) in enumerate(arr):
  last=-1
  while stack and (arr[stack[-1]][2],arr[stack[-1]][0])>(p,k):last=stack.pop()
  if stack:right[stack[-1]]=i
  if last>=0:left[i]=last
  stack.append(i)
 def build(i,depth,anc):
  if i<0:return ZERO
  k,v,_=arr[i];l=build(left[i],depth+1,anc+1);r=build(right[i],depth+1,anc+1);b=b'T1'+k+v+l+r
  t.paths[k]=(anc+1)*len(b);t.depths[k]=depth+1
  return t.put(b,tuple(x for x in (l,r) if x!=ZERO))
 return t,build(stack[0],0,0) if stack else ZERO
def radix(rows):
 t=Model();a=[(k,k.hex(),sha(v)) for k,v in sorted(rows.items())]
 def build(arr,at,anc,dep):
  if len(arr)==1:
   k,_,v=arr[0];b=b'L1'+k+v;t.paths[k]=anc+len(b);t.depths[k]=dep+1;return t.put(b)
  low,high=arr[0][1],arr[-1][1];j=at
  while low[j]==high[j]:j+=1
  groups=collections.defaultdict(list)
  for x in arr:groups[int(x[1][j],16)].append(x)
  # Whole prefix anchored in canonical encoding; one-byte nibble depth.
  prefix=low[:j].encode();n=4+len(prefix)+33*len(groups)
  kids=[];b=b'R1'+bytes([j,len(groups)])+prefix
  for g,rs in sorted(groups.items()):
   h=build(rs,j+1,anc+n,dep+1);kids.append(h);b+=bytes([g])+h
  assert len(b)==n
  return t.put(b,tuple(kids))
 return t,build(a,0,0,0) if a else ZERO
def grouped(rows,depth):
 t=Model();groups=collections.defaultdict(list)
 for k,v in sorted(rows.items()):groups[k.hex()[:depth]].append((k,sha(v)))
 prefixes={}
 for p,rs in groups.items():
  b=b'G1'+bytes([depth])+p.encode()+struct.pack('<I',len(rs))+b''.join(k+v for k,v in rs)
  h=t.put(b);prefixes[p]=(h,rs,len(b))
 def build(ps,at,anc,dep):
  if at==depth:
   p=ps[0];h,rs,n=prefixes[p]
   for k,_ in rs:t.paths[k]=anc+n;t.depths[k]=dep+1
   return h
  subs=collections.defaultdict(list)
  for p in ps:subs[int(p[at],16)].append(p)
  b=b'P1'+bytes([at,len(subs)])+ps[0][:at].encode();sz=len(b)+33*len(subs);kids=[]
  for g,q in sorted(subs.items()):
   h=build(q,at+1,anc+sz,dep+1);kids.append(h);b+=bytes([g])+h
  return t.put(b,tuple(kids))
 return t,build(sorted(prefixes),0,0,0) if prefixes else ZERO
rows={};previous={};retained=collections.defaultdict(dict);sample=None
for label in ('base','interleaved','settled','epoch9','epoch10','epoch11'):
 ops=0
 for l in gzip.open(root/(label+'.jsonl.gz'),'rt'):
  x=json.loads(l);k=bytes.fromhex(x['key']);v=x['value'];ops+=1
  if v is None:rows.pop(k,None)
  else:rows[k]=v.encode()
 assert rootdigest(rows)==oracle[label]['rowSHA']
 for name,fn in [('treap',treap),('radix',radix),('group2',lambda r:grouped(r,2)),('group3',lambda r:grouped(r,3)),('group4',lambda r:grouped(r,4))]:
  start=time.perf_counter_ns();m,h=fn(rows);elapsed=time.perf_counter_ns()-start;m.verify(h)
  # Independent insertion order does not change history-independent root.
  if label in ('base','epoch11'):
   other,hh=fn(dict(reversed(list(rows.items()))));assert hh==h and other.nodes==m.nodes
  old=previous.get(name,{});fresh=set(m.nodes)-set(old);ret=retained[name];known=set(ret);ret.update(m.nodes)
  ks=sorted(rows);chosen=[ks[(i*7919)%len(ks)] for i in range(32)]
  print(json.dumps(dict(label=label,mode=name,rows=len(rows),ops=ops,root=h.hex(),logicalSHA=oracle[label]['rowSHA'],nodes=len(m.nodes),current_bytes=m.bytes(),new_nodes=len(fresh),new_bytes=sum(len(m.nodes[d][0]) for d in fresh),all_retained_nodes=len(ret),all_retained_bytes=sum(len(x[0]) for x in ret.values()),new_ever_bytes=sum(len(m.nodes[d][0]) for d in set(m.nodes)-known),proof_avg=sum(m.paths[k] for k in chosen)//len(chosen),proof_max=max(m.paths[k] for k in chosen),max_depth=max(m.depths.values()),full_model_ns=elapsed,exact=True),sort_keys=True),flush=True)
  previous[name]=m.nodes
