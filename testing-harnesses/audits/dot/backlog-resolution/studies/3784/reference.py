"""Exact small offline common-anchor placement DP on actual CPU checkpoint bytes."""
import pathlib,sys,json,struct,hashlib,zlib,functools
root=pathlib.Path(sys.argv[1]);pins=json.load(open(sys.argv[2]))
def plane(b):return b''.join(b[i::8]for i in range(8))
def unplane(b):
 n=len(b)//8;o=bytearray(len(b))
 for i in range(8):o[i::8]=b[i*n:(i+1)*n]
 return bytes(o)
def xor(a,b):assert len(a)==len(b);return bytes(i^j for i,j in zip(a,b))
sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for seed in (17,43,91):
 raw={};hashes={}
 for p in pins:
  if p['seed']!=seed:continue
  f=(root/f"{seed}-{p['cut']}"/'state.safetensors').read_bytes();assert sha(f)==p['sha256']
  n=struct.unpack_from('<Q',f)[0]+8;head,body=f[:n],f[n:];words=len(body)//8;cuts=[words*i//4*8 for i in range(5)]
  raw[p['cut']]=[head]+[body[cuts[i]:cuts[i+1]]for i in range(4)];hashes[p['cut']]=p['sha256']
 steps=list(raw);full={};delta={};wires={}
 for t,state in raw.items():
  for s,v in enumerate(state):
   arms=[(0,zlib.compress(v,3))]
   if s:arms.append((1,zlib.compress(plane(v),3)))
   k,w=min(arms,key=lambda x:(len(x[1]),x[0]));full[t,s]=len(w)+117;wires[t,s,0]=(k,w)
   if s:
    for p in steps:
     if p>=t:break
     d=xor(v,raw[p][s]);arms=[(2,zlib.compress(d,3)),(3,zlib.compress(plane(d),3))]
     k,w=min(arms,key=lambda x:(len(x[1]),x[0]));delta[t,s,p]=len(w)+117;wires[t,s,p]=(k,w)
 def replay(path):
  got={};cold={}
  for t in steps:
   for s in range(5):
    p=path[t,s];k,w=wires[t,s,p];v=zlib.decompress(w)
    if k in (1,3):v=unplane(v)
    if p:v=xor(v,got[p,s])
    assert v==raw[t][s];got[t,s]=v
    cold[t,s]=len(w)+117+(cold[p,s]if p else 0)
   assert sha(b''.join(got[t,s]for s in range(5)))==hashes[t]
  return [sum(cold[t,s]for s in range(5))for t in steps]
 def solve(mul,maxseg,fixed=False):
  @functools.lru_cache(None)
  def segment(a,b,s):
   # Each state only needs last cold closure: future cost of a predecessor
   # delta depends on it; fixed segment anchor cost is known. Maintain the
   # Pareto frontier of exact total stored cost and last cold closure.
   states=[(full[a,s],full[a,s],(0,))]
   for t in range(a+1,b+1):
    generated=[]
    for cost,last,path in states:
     options=[(full[t,s],full[t,s],0)]
     if s:
      for p in sorted({a,t-1}):
       w=delta[t,s,p];cold=w+(full[a,s]if p==a else last)
       if cold*100<=mul*full[t,s]:options.append((w,cold,p))
     for w,cold,p in options:generated.append((cost+w,cold,path+(p,)))
    states=[];best=None
    for cost,cold,path in sorted(generated,key=lambda x:(x[1],x[0],x[2])):
     if best is None or cost<best:states.append((cost,cold,path));best=cost
   return min(states,key=lambda x:(x[0],x[1],x[2]))
  end=steps[-1];dp={end+1:(0,(),{})}
  for a in reversed(steps):
   cand=[]
   endpoints=[min(end,a+maxseg-1)]if fixed else range(a,min(end,a+maxseg-1)+1)
   for b in endpoints:
    shard=[segment(a,b,s)for s in range(5)]
    cost=sum(x[0]for x in shard);rest=dp[b+1]
    path={(t,s):shard[s][2][t-a]for t in range(a,b+1)for s in range(5)}
    path.update(rest[2]);cand.append((cost+rest[0],(a,)+rest[1],path))
   dp[a]=min(cand,key=lambda x:(x[0],len(x[1]),x[1]))
  cost,anchors,path=dp[steps[0]];cold=replay(path)
  # Verify exact constrained per-shard path, not just aggregate observed bound.
  cc={}
  for t in steps:
   for s in range(5):
    p=path[t,s];w=full[t,s] if not p else delta[t,s,p];cc[t,s]=w+(cc[p,s]if p else 0)
    assert cc[t,s]*100<=mul*full[t,s]
  assert sum(sum(full[t,s]if not path[t,s]else delta[t,s,path[t,s]]for s in range(5))for t in steps)==cost
  return dict(stored=cost,anchors=anchors,cold=cold,parents=[[path[t,s]for s in range(5)]for t in steps])
 for mul in (150,200,300,400):
  for maxseg in (4,8,13):
   a=solve(mul,maxseg);f=solve(mul,maxseg,True);assert a['stored']<=f['stored']
   rows.append(dict(seed=seed,maxseg=maxseg,maxcold_pct=mul,optimal=a,fixed=f))
print(json.dumps(rows,sort_keys=True,separators=(',',':')))
