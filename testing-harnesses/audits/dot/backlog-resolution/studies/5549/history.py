import pathlib,collections,hashlib,gzip,bisect,json,random,time,heapq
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
  if len(seen)>=100000:return ('refused',()),frozenset(seen),edges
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
def potentials(g,landmarks,N):
 ans={};work=0
 for i,s in enumerate(landmarks):
  for di in (0,1):
   p,w=one(g,s,di,N);ans[i,di]=p;work+=w
 return ans,work
def one(g,s,di,N):
 m=g[di];p={s:0};q=collections.deque([s]);work=0
 while q:
  u=q.popleft();d=p[u]+1
  for v,l in m.get(u,()):
   work+=1
   if v not in p:p[v]=d;q.append(v)
 return p,work
def valid(p,di,edges,N):
 return all((p.get(b,N)<=p.get(a,N)+1 if di==0 else p.get(a,N)<=p.get(b,N)+1) for a,b,l in edges)
def astar(g,Q,ps,N):
 src,dst,di,lab,depth=Q
 def h(v):
  x=0
  for (_,dd),p in ps.items():
   a,b=p.get(v,N),p.get(dst,N)
   x=max(x,b-a if di==dd else a-b)
  return x
 q=[(h(src),0,src)];dist={src:0};parent={};edges=nodes=0
 while q:
  f,ng,u=heapq.heappop(q);d=-ng
  if dist.get(u)!=d:continue
  if f>depth:break
  nodes+=1
  if u==dst:
   v=u;path=[]
   while v!=src:
    a,l=parent[v];assert dist[a]==dist[v]-1 and (v,l) in g[di].get(a,());path.append((a,v,l));v=a
   assert len(path)==d
   return ('found',d),edges,nodes
  if d>=depth:continue
  for v,l in g[di].get(u,()):
   edges+=1
   if lab is not None and l!=lab:continue
   n=d+1
   if n<dist.get(v,1<<64):
    dist[v]=n;parent[v]=(u,l);heapq.heappush(q,(n+h(v),-n,v))
 return ('absent',None),edges,nodes
def evaluate(name,getter,nodes):
 N=len(nodes);prior=None;queries=None;survive={};adaptive={};sums=collections.Counter();results=[];per=[]
 for k in cuts:
  edge=set(getter(k));g=adj(edge)
  if queries is None:
   queries=choose(g,nodes)
   # fixed initial-degree diverse landmarks, not selected by query outcomes.
   degree=sorted(nodes,key=lambda v:(len(g[0].get(v,()))+len(g[1].get(v,())),v))
   landmarks=[degree[(len(degree)-1)*q//8]for q in (1,2,3,4,5,6,7,8)]
   assert len(set(landmarks))==8
  added=edge-prior if prior is not None else set();prior=edge
  fresh,w=potentials(g,landmarks,N);sums['fresh_build_edges']+=w
  if not adaptive:adaptive=fresh.copy();survive=fresh.copy();sums['adaptive_build_edges']+=w
  else:
   for key,p in list(adaptive.items()):
    di=key[1];sums['adaptive_added_checks']+=len(added)
    if not valid(p,di,added,N):
     new,w=one(g,landmarks[key[0]],di,N);adaptive[key]=new;sums['adaptive_build_edges']+=w;sums['refreshed_potentials']+=1
   for key,p in list(survive.items()):
    di=key[1];sums['survival_added_checks']+=len(added)
    if not valid(p,di,added,N):del survive[key]
  for group in (fresh,adaptive,survive):
   assert all(valid(p,key[1],edge,N)for key,p in group.items())
  for i,Q in enumerate(queries):
   base,dep,w=bfs(g,Q);assert base[0]!='refused';truth=(base[0],len(base[1])if base[0]=='found'else None);sums['bfs_edges']+=w
   for label,p in [('fresh',fresh),('adaptive',adaptive),('survive',survive)]:
    got,w,n=astar(g,Q,p,N);assert got==truth,(name,k,i,label,truth,got);sums[label+'_edges']+=w;sums[label+'_nodes']+=n
   results.append((k,i,truth))
  per.append((k,len(survive),len(adaptive)))
 rec={'dataset':name,'cuts':len(cuts),'queries':len(results),'landmarks':8,'potentials':16,'surviving_by_cut':per,**sums,'distance_sha256':hashlib.sha256(json.dumps(results,separators=(',',':')).encode()).hexdigest()}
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
(o/'landmark-history.json').write_text(json.dumps(results,indent=2)+'\n')
