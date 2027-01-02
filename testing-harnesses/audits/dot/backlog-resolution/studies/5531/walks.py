import pathlib,collections,hashlib,struct,gzip,random,bisect,json,datetime,time
P=pathlib.Path(__file__).resolve().parents[1];out=pathlib.Path(__file__).parent/'out'
p=P/'5506/degree.py';ns={'__file__':str(p)};exec(p.read_text().split('\ncarriers=[]')[0],ns)
N=122
def at(ls,t):
 j=bisect.bisect_right(ls,(t,1<<64))-1
 return ls[j][1]if j>=0 else 0
def evaluate(name,rows,coords,edgesGetter=None):
 nodes=sorted(set(rows[0])|set(rows[1]));timeline=[[]for _ in range(N+1)]
 for d in range(2):
  for v,ds in rows[d].items():
   for label,ls in ds.items():
    for t,n in ls:timeline[t].append((d,v,label,n))
 state=[collections.defaultdict(dict),collections.defaultdict(dict)];matrix=collections.Counter();results=[];baseVisits=incVisits=baseProducts=incProducts=deltaProducts=selectedProducts=selectedLocal=selectedDelta=0;enumerated=0;eventEntries=0
 def local(v):
  i=state[1].get(v,{});o=state[0].get(v,{})
  return {(a,b):n*m for a,n in i.items()for b,m in o.items()}
 def apply(m,sign):
  for k,n in m.items():
   matrix[k]+=sign*n
   assert matrix[k]>=0
   if not matrix[k]:del matrix[k]
 for t in range(N):
  changes=collections.defaultdict(list)
  for d,v,l,n in timeline[t]:changes[v].append((d,l,n))
  eventEntries+=len(timeline[t]);incVisits+=len(changes)
  for v,es in changes.items():
   # Independent old and new local products, then compare both signed bilinear factorizations.
   oi=state[1].get(v,{}).copy();oo=state[0].get(v,{}).copy()
   old=local(v)
   for d,l,n in es:
    if n:state[d][v][l]=n
    else:state[d][v].pop(l,None)
   ni=state[1].get(v,{});no=state[0].get(v,{})
   new=local(v)
   di={k:ni.get(k,0)-oi.get(k,0) for k in ni.keys()|oi.keys() if ni.get(k,0)!=oi.get(k,0)}
   do={k:no.get(k,0)-oo.get(k,0) for k in no.keys()|oo.keys() if no.get(k,0)!=oo.get(k,0)}
   expected=collections.Counter(new);expected.subtract(old);expected={k:n for k,n in expected.items() if n}
   def product_delta(l1,r1,l2,r2):
    m=collections.Counter()
    for l,r in ((l1,r1),(l2,r2)):
     for a,n in l.items():
      for b,vv in r.items():m[a,b]+=n*vv
    return {k:n for k,n in m.items() if n}
   x=product_delta(di,oo,ni,do);y=product_delta(di,no,oi,do)
   assert x==y==expected
   stock=len(old)+len(new);cx=len(di)*len(oo)+len(ni)*len(do);cy=len(di)*len(no)+len(oi)*len(do)
   incProducts+=stock;deltaProducts+=min(cx,cy)
   if min(cx,cy)<stock:
    selectedDelta+=1;chosen=x if cx<=cy else y;selectedProducts+=min(cx,cy)
   else:
    selectedLocal+=1;chosen=expected;selectedProducts+=stock
   apply(chosen,1)
  direct=collections.Counter()
  for v in nodes:
   baseVisits+=1
   i={l:at(ls,t)for l,ls in rows[1].get(v,{}).items()};o={l:at(ls,t)for l,ls in rows[0].get(v,{}).items()}
   i={l:n for l,n in i.items()if n};o={l:n for l,n in o.items()if n}
   assert state[0].get(v,{})==o and state[1].get(v,{})==i
   for a,n in i.items():
    for b,m in o.items():direct[a,b]+=n*m;baseProducts+=1
  assert matrix==direct;results.append(dict(matrix))
  if edgesGetter is not None and t in(3,15,42,70,102,117):
   # Independent bounded explicit edge-pair enumeration at real medium centers.
   edges=edgesGetter(t);incoming=collections.defaultdict(list);outgoing=collections.defaultdict(list)
   for u,v,l in edges:outgoing[u].append((v,l));incoming[v].append((u,l))
   for v in nodes[13::max(1,len(nodes)//28)]:
    a,b=incoming[v],outgoing[v]
    if len(a)*len(b)>100000:continue
    real=collections.Counter((il,ol)for _,il in a for _,ol in b);assert real==local(v);enumerated+=len(a)*len(b)
 # complete terminal degree extinction check: no persistent phantom at N.
 for d,v,l,n in timeline[N]:
  if n:state[d][v][l]=n
  else:state[d][v].pop(l,None)
 assert not any(d for v in nodes for d in (state[0].get(v,{}),state[1].get(v,{})))
 blocks=[sorted((a,b,n)for (a,b),n in m.items())for m in results];ordinal=collections.Counter();elapsed=collections.Counter()
 for i,m in enumerate(results):
  for k,v in m.items():ordinal[k]+=v;elapsed[k]+=v*(coords[i+1]-coords[i])
 res={'dataset':name,'cuts':N,'vertices':len(nodes),'degree_event_entries':eventEntries,'full_center_visits':baseVisits,'incremental_center_visits':incVisits,'full_nonzero_products':baseProducts,'incremental_products_old_new':incProducts,'delta_products':deltaProducts,'adaptive_products':selectedProducts,'local_vertices':selectedLocal,'delta_vertices':selectedDelta,'explicit_walks_checked':enumerated,'max_walks':max(sum(m.values())for m in results),'ordinal_walk_area':sum(ordinal.values()),'step_hold_walk_seconds':sum(elapsed.values()),'matrix_sha256':hashlib.sha256(json.dumps(blocks,separators=(',',':')).encode()).hexdigest()}
 print(res,flush=True);return res
results=[];rows=[]
for d in range(2):
 b=(P/f'5506/out/degree{d}.carrier').read_bytes();rr,_=ns['table'](b,b'ZGD1',d,60);m={}
 for r in rr:m.update(ns['decode'](ns['payload'](b,r),r))
 rows.append(m)
dates=[int(datetime.datetime.strptime(x['name'].removeprefix('as-caida').removesuffix('.txt'),'%Y%m%d').replace(tzinfo=datetime.timezone.utc).timestamp())for x in ns['source']['revision_manifest']]
# Independent exact original adjacency interval carrier to enumerate selected
# actual CAIDA paths without using the degree carrier for edge identity.
old=(P/'5486/out/dir0.carrier').read_bytes();adrows,_=ns['table'](old,b'ZGT1',0,60);records={}
for r in adrows:records.update(ns['adjacency'](ns['payload'](old,r)))
def caida(t):return ((v,w,l)for v,ls in records.items()for w,l,sp in ls if any(a<=t<b for a,b in sp))
results.append(evaluate('CAIDA',rows,dates+[dates[-1]],caida))
p=P/'5517/holdout.py';s={'__file__':str(p)};exec(p.read_text().split('\nresults=[]')[0],s)
for file,(sha,n,vertices)in s['fixtures'].items():
 data=(s['root']/file).read_bytes();assert s['hu'](data).hex()==sha
 ev=sorted((t,a,b)for a,b,t in (tuple(map(int,l.split()))for l in gzip.decompress(data).splitlines()if l.strip()and not l.startswith(b'#')));assert len(ev)==n
 start=ev[0][0];span=ev[-1][0]-start+1;cuts=[start+(span*(i+1)+N-1)//N for i in range(N)]
 for days in (7,30):
  pairs=collections.defaultdict(list)
  for stamp,u,v in ev:
   lo=bisect.bisect_right(cuts,stamp);hi=bisect.bisect_right(cuts,stamp+days*86400)
   if lo>=hi:continue
   ls=pairs[u,v]
   if ls and lo<=ls[-1][1]:ls[-1]=(ls[-1][0],max(hi,ls[-1][1]))
   else:ls.append((lo,hi))
  nodes=sorted({v for a,b in pairs for v in(a,b)});d=[{v:[]for v in nodes},{v:[]for v in nodes}]
  for (u,v),sp in pairs.items():d[0][u].append((v,sp));d[1][v].append((u,sp))
  r=[{v:{0:s['degrees'](ls)}for v,ls in d[k].items()}for k in range(2)]
  def getter(t):return ((u,v,0)for (u,v),sp in pairs.items()if any(a<=t<b for a,b in sp))
  results.append(evaluate(f'{file}:{days}d',r,cuts+[cuts[-1]],getter))
prior=json.loads((P/'5528/out/walks.json').read_text());assert [r['matrix_sha256']for r in results]==[r['matrix_sha256']for r in prior]
(out/'walks.json').write_text(json.dumps(results,indent=2)+'\n')
