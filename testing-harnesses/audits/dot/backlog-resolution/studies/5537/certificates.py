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
def certified_bfs(graph,Q):
 src,dst,di,lab,depth=Q
 if src==dst:return ('found',0),{},(),0,0,0
 m=graph[di];pred={src:None};dist={src:0};queue=collections.deque([src]);visits=0;edges=0
 while queue:
  v=queue.popleft();d=dist[v]
  if d==depth:continue
  if visits>=20000:return ('refused',None),{},(),0,edges,visits
  visits+=1
  for w,l in m.get(v,()):
   edges+=1
   if lab is not None and l!=lab:continue
   if w in pred:continue
   pred[w]=(v,l);dist[w]=d+1
   if w==dst:
    cap=d+1;path=[];z=w
    while pred[z] is not None:
     u,ll=pred[z];path.append((u,z,ll));z=u
    return ('found',cap),{u:dd for u,dd in dist.items() if dd<cap},tuple(reversed(path)),cap,edges,visits
   queue.append(w)
 cap=depth+1
 return ('absent',None),{u:dd for u,dd in dist.items()if dd<cap},(),cap,edges,visits
def certify(edges,Q,p,path,cap):
 src,dst,di,lab,depth=Q
 if cap==0:return src==dst and not path
 if p.get(src,cap)!=0 or p.get(dst,cap)!=cap:return False
 if path:
  if path[0][0]!=src or path[-1][1]!=dst or len(path)!=cap:return False
  if any(a[1]!=b[0] for a,b in zip(path,path[1:])):return False
  for u,v,l in path:
   if lab is not None and l!=lab:return False
  if any(((u,v,l) if di==0 else (v,u,l)) not in edges for u,v,l in path):return False
 return True
def evaluate(name,getter,nodes):
 prior=None;queries=None;cache={};sums=collections.Counter();results=[];maxDeps=0
 for k in cuts:
  edge=set(getter(k));g=adj(edge)
  if queries is None:queries=choose(g,nodes)
  added=edge-prior if prior is not None else set();removed=prior-edge if prior is not None else set();prior=edge
  sums['added']+=len(added);sums['removed']+=len(removed)
  for i,Q in enumerate(queries):
   true,p,path,cap,work,expanded=certified_bfs(g,Q);ordinary,_,ordinary_work=bfs(g,Q)
   assert ordinary[0]==true[0] and (true[0]!='found' or len(ordinary[1])==true[1]) and work==ordinary_work
   sums['queries']+=1;sums['full_edges']+=work;sums['full_expanded']+=expanded;sums['refused']+=true[0]=='refused'
   old=cache.get(i);reuse=False
   if old is not None:
    answer,low,oldpath,limit=old;di,lab=Q[2:4]
    if answer[0]=='found':
     witness_removed=any(((u,v,l) if di==0 else(v,u,l))in removed for u,v,l in oldpath)
    else:witness_removed=False
    violated=False
    for a,b,l in added:
     if lab is not None and l!=lab:continue
     u,v=(a,b)if di==0 else(b,a);sums['potential_edge_checks']+=1
     if low.get(v,limit)>low.get(u,limit)+1:violated=True;break
    reuse=not witness_removed and not violated
    sums['witness_invalid']+=witness_removed;sums['potential_invalid']+=violated
    if reuse:
     assert answer==true,(name,k,i,Q,answer,true)
     assert certify(edge,Q,low,oldpath,limit)
     sums['reuse']+=1;sums['saved_edges']+=work;sums['saved_expanded']+=expanded
   if not reuse:
    if true[0]=='refused':cache.pop(i,None)
    else:
     assert certify(edge,Q,p,path,cap)
     # Full certificate verification independently examines all applicable edges, not only BFS trace.
     di,lab=Q[2:4]
     for a,b,l in edge:
      if lab is not None and l!=lab:continue
      u,v=(a,b)if di==0 else(b,a)
      assert p.get(v,cap)<=p.get(u,cap)+1
     cache[i]=(true,p,path,cap)
   results.append((k,i,true))
  maxDeps=max(maxDeps,sum(len(v[1])for v in cache.values()))
 rec={'dataset':name,'cuts':len(cuts),'fixed_queries':len(queries),'max_potential_memberships':maxDeps,'minimum_u32_pair_bytes':8*maxDeps,**sums,'distance_sha256':hashlib.sha256(json.dumps(results,separators=(',',':')).encode()).hexdigest()}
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
(o/'certificates.json').write_text(json.dumps(results,indent=2)+'\n')
