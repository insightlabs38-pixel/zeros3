import pathlib,collections,hashlib,gzip,bisect,json,random,time
P=pathlib.Path(__file__).resolve().parents[1];o=pathlib.Path(__file__).parent/'out'
q=P/'5506/degree.py';ns={'__file__':str(q)};exec(q.read_text().split('\ncarriers=[]')[0],ns)
N=122;cuts=[0,1,2,3,7,15,23,31,41,55,70,90,102,117,121]
def adj(edges):
 out=collections.defaultdict(list);inc=collections.defaultdict(list)
 for a,b,l in edges:out[a].append((b,l));inc[b].append((a,l))
 return [{v:sorted(ls)for v,ls in m.items()}for m in (out,inc)]
def bfs(graph,Q):
 src,dst,di,lab,depth=Q
 if src==dst:return ('found',()),frozenset(),0
 m=graph[di];pred={src:None};queue=collections.deque([(src,0)]);seen=set();edges=0
 while queue:
  v,d=queue.popleft()
  if d==depth:continue
  if len(seen)>=20000:return ('refused',()),frozenset(seen),edges
  seen.add(v)
  for w,l in m.get(v,()):
   edges+=1
   if lab is not None and l!=lab:continue
   if w in pred:continue
   pred[w]=(v,l)
   if w==dst:
    ans=[];z=w
    while pred[z] is not None:
     u,ll=pred[z];ans.append((u,z,ll));z=u
    return ('found',tuple(reversed(ans))),frozenset(seen),edges
   queue.append((w,d+1))
 return ('absent',()),frozenset(seen),edges
def choose(g,nodes):
 rng=random.Random(5536);res=[]
 for di in range(2):
  d=g[di];eligible=sorted(d)
  for r in range(12):
   a=rng.choice(eligible);b,l=rng.choice(d[a]);lab=l if r%2 else None
   if r>=4 and d.get(b):
    c,ll=rng.choice(d[b]);b=c
    if lab is not None and ll!=lab:lab=None
   if r>=8:b=rng.choice(nodes)
   res.append((a,b,di,lab,[2,4,100000][r%3]))
  for r in range(8):res.append((rng.choice(nodes),rng.choice(nodes),di,None,[2,4,100000][r%3]))
 return res
def evaluate(name,getter,nodes):
 prior=None;queries=None;cache={};sums=collections.Counter();results=[];maxDeps=0
 for k in cuts:
  edge=set(getter(k));g=adj(edge)
  if queries is None:queries=choose(g,nodes)
  delta=edge^prior if prior is not None else set();prior=edge
  changed=[collections.defaultdict(set),collections.defaultdict(set)];both=set()
  for a,b,l in delta:changed[0][a].add(l);changed[1][b].add(l);both.update((a,b))
  for i,Q in enumerate(queries):
   true,deps,work=bfs(g,Q);sums['queries']+=1;sums['full_edges']+=work;sums['full_expanded']+=len(deps);sums['refused']+=true[0]=='refused'
   old=cache.get(i);reuse=False;coarse=False
   if old and prior is not None:
    answer,dep=old;di,lab=Q[2:4]
    coarse=not bool(dep&both)
    reuse=all(not changed[di].get(v) or lab is not None and lab not in changed[di][v] for v in dep)
    if coarse:assert reuse
    sums['coarse_safe']+=coarse
    if reuse:
     assert answer==true,(name,k,i,Q,answer,true);sums['reuse']+=1;sums['saved_edges']+=work;sums['saved_expanded']+=len(deps)
   if not reuse:
    if true[0]=='refused':cache.pop(i,None)
    else:cache[i]=(true,deps)
   else:
    # Same sorted inspected lists guarantee same deterministic trace.
    assert deps==cache[i][1]
   results.append((k,i,true))
  maxDeps=max(maxDeps,sum(len(v[1])for v in cache.values()));sums['delta_edges']+=len(delta)
 rec={'dataset':name,'cuts':len(cuts),'fixed_queries':len(queries),'max_dependency_memberships':maxDeps,'minimum_sorted_u32_bytes':4*maxDeps,**sums,'answer_sha256':hashlib.sha256(json.dumps(results,separators=(',',':')).encode()).hexdigest()}
 print(rec,flush=True);return rec
carrier=(P/'5486/out/dir0.carrier').read_bytes();rr,_=ns['table'](carrier,b'ZGT1',0,60);records={}
for r in rr:records.update(ns['adjacency'](ns['payload'](carrier,r)))
nodes=sorted(set(records)|{w for ls in records.values()for w,_,_ in ls})
def caida(t):return ((v,w,l)for v,ls in records.items()for w,l,sp in ls if any(a<=t<b for a,b in sp))
results=[evaluate('CAIDA',caida,nodes)]
p=P/'5517/holdout.py';s={'__file__':str(p)};exec(p.read_text().split('\nresults=[]')[0],s)
for file,(sha,n,vertices)in s['fixtures'].items():
 data=(s['root']/file).read_bytes();assert s['hu'](data).hex()==sha
 ev=sorted((t,a,b)for a,b,t in(tuple(map(int,l.split()))for l in gzip.decompress(data).splitlines()if l.strip()and not l.startswith(b'#')));assert len(ev)==n
 start=ev[0][0];span=ev[-1][0]-start+1;ts=[start+(span*(i+1)+N-1)//N for i in range(N)]
 for days in (7,30):
  pairs=collections.defaultdict(list)
  for stamp,u,v in ev:
   lo=bisect.bisect_right(ts,stamp);hi=bisect.bisect_right(ts,stamp+days*86400)
   if lo>=hi:continue
   ls=pairs[u,v]
   if ls and lo<=ls[-1][1]:ls[-1]=(ls[-1][0],max(hi,ls[-1][1]))
   else:ls.append((lo,hi))
  nodes=sorted({v for a,b in pairs for v in(a,b)})
  def getter(t):return ((u,v,0)for (u,v),sp in pairs.items()if any(a<=t<b for a,b in sp))
  results.append(evaluate(f'{file}:{days}d',getter,nodes))
(o/'dependencies.json').write_text(json.dumps(results,indent=2)+'\n')
