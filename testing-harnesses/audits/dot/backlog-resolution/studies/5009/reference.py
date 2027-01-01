"""Canonical ordered content commitment sidecar for actual SQLite-derived record cuts.
Full rebuild model, actual per-node bytes and exact hash reuse, no native CPU or security protocol claim.
"""
import collections,gzip,hashlib,json,pathlib,struct,sys,time
root=pathlib.Path(sys.argv[1])
def sha(b):return hashlib.sha256(b).digest()
def rootdigest(rows):
 h=hashlib.sha256(b'ZeroS3 sqlite logical rows reference v1\0')
 for k,v in sorted(rows.items()):h.update(len(k).to_bytes(4,'little'));h.update(k);h.update(len(v).to_bytes(8,'little'));h.update(v)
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
  k,v,_=arr[i];l=build(left[i],depth+1,anc+1);r=build(right[i],depth+1,anc+1);b=b'T2'+struct.pack('<H',len(k))+k+v+l+r
  t.depths[k]=depth+1
  return t.put(b,tuple(x for x in (l,r) if x!=ZERO))
 h=build(stack[0],0,0) if stack else ZERO
 def paths(i,acc):
  if i<0:return
  k,v,_=arr[i];acc+=4+len(k)+96;t.paths[k]=acc;paths(left[i],acc);paths(right[i],acc)
 if stack:paths(stack[0],0)
 return t,h
def radix(rows):
 t=Model();a=[(k,k.hex(),sha(v)) for k,v in sorted(rows.items())]
 def build(arr,at,anc,dep):
  if len(arr)==1:
   k,_,v=arr[0];b=b'L2'+struct.pack('<H',len(k))+k+v;t.paths[k]=anc+len(b);t.depths[k]=dep+1;return t.put(b)
  low,high=arr[0][1],arr[-1][1];j=at
  while low[j]==high[j]:j+=1
  groups=collections.defaultdict(list)
  for x in arr:groups[int(x[1][j],16)].append(x)
  # Whole prefix anchored in canonical encoding; one-byte nibble depth.
  prefix=low[:j].encode();n=5+len(prefix)+33*len(groups)
  kids=[];b=b'R2'+struct.pack('<HB',j,len(groups))+prefix
  for g,rs in sorted(groups.items()):
   h=build(rs,j+1,anc+n,dep+1);kids.append(h);b+=bytes([g])+h
  assert len(b)==n
  return t.put(b,tuple(kids))
 return t,build(a,0,0,0) if a else ZERO
def grouped(rows,depth,hashkey=False):
 t=Model();groups=collections.defaultdict(list)
 for k,v in sorted(rows.items()):groups[(sha(k).hex() if hashkey else k.hex())[:depth]].append((k,sha(v)))
 prefixes={}
 for p,rs in groups.items():
  b=b'G2'+bytes([depth,int(hashkey)])+p.encode()+struct.pack('<I',len(rs))+b''.join(struct.pack('<H',len(k))+k+v for k,v in rs)
  h=t.put(b);prefixes[p]=(h,rs,len(b))
 def build(ps,at,anc,dep):
  if at==depth:
   p=ps[0];h,rs,n=prefixes[p]
   for k,_ in rs:t.paths[k]=anc+n;t.depths[k]=dep+1
   return h
  subs=collections.defaultdict(list)
  for p in ps:subs[int(p[at],16)].append(p)
  b=b'P2'+bytes([at,len(subs),int(hashkey)])+ps[0][:at].encode();sz=len(b)+33*len(subs);kids=[]
  for g,q in sorted(subs.items()):
   h=build(q,at+1,anc+sz,dep+1);kids.append(h);b+=bytes([g])+h
  return t.put(b,tuple(kids))
 return t,build(sorted(prefixes),0,0,0) if prefixes else ZERO

allrows=[]
for p in sorted(root.rglob('*')):
 if not p.is_file() or p.is_symlink():continue
 k=p.relative_to(root).as_posix().encode()+b'\0'
 b=p.read_bytes();v=json.dumps(dict(size=len(b),sha256=hashlib.sha256(b).hexdigest()),sort_keys=True,separators=(',',':')).encode()
 allrows.append((k,v))
assert len(allrows)>8000
rows=dict(allrows[:8000]);prev={};retained=collections.defaultdict(dict)
source=hashlib.sha256()
for k,v in allrows:source.update(struct.pack('<I',len(k))+k+v)
print(json.dumps(dict(kind='source',files=len(allrows),sourceSHA=source.hexdigest(),base=8000),sort_keys=True),flush=True)
for label in ('base','scatter32','dense32','mixed512','revert'):
 if label!='base':
  if label=='revert':rows=dict(allrows[:8000])
  else:
   count=512 if label=='mixed512' else 32
   for i in range(count):
    j=(i*7919+211)%8000 if label!='dense32' else 2000+i
    k,_=allrows[j]
    if i%7==0:rows.pop(k,None)
    else:rows[k]=allrows[8000+(i*17)%(len(allrows)-8000)][1]
    if label=='mixed512' and i%8==0:
     k,v=allrows[8000+i%(len(allrows)-8000)];rows[k]=v
 for name,fn in [('treap',treap),('radix',radix),('natural2',lambda r:grouped(r,2)),('natural3',lambda r:grouped(r,3)),('natural4',lambda r:grouped(r,4)),('hashed3',lambda r:grouped(r,3,True))]:
  start=time.perf_counter_ns();m,h=fn(rows);elapsed=time.perf_counter_ns()-start;m.verify(h)
  if label=='revert':
   other,hh=fn(dict(allrows[:8000]));assert hh==h and m.nodes==other.nodes
  old=prev.get(name,{});fresh=set(m.nodes)-set(old);ret=retained[name];known=set(ret);ret.update(m.nodes)
  keys=sorted(rows);chosen=[keys[(i*7919)%len(keys)] for i in range(32)]
  print(json.dumps(dict(kind='geometry',label=label,mode=name,rows=len(rows),root=h.hex(),logicalSHA=rootdigest(rows),nodes=len(m.nodes),current_bytes=m.bytes(),new_nodes=len(fresh),new_bytes=sum(len(m.nodes[d][0]) for d in fresh),all_retained_nodes=len(ret),all_retained_bytes=sum(len(x[0]) for x in ret.values()),new_ever_bytes=sum(len(m.nodes[d][0]) for d in set(m.nodes)-known),proof_avg=sum(m.paths[k] for k in chosen)//len(chosen),proof_max=max(m.paths[k] for k in chosen),max_depth=max(m.depths.values()),full_model_ns=elapsed,exact=True),sort_keys=True),flush=True)
  prev[name]=m.nodes
