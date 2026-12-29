"""Actual exact query batching geometry and bounded envelope partition oracle."""
import json,pathlib,re
root=pathlib.Path(__file__).resolve().parents[1]
s=(root/'3866/out/panel.txt').read_text()
p=re.compile(r'proof-trace3866 query=(\d+) pieces=\[([^]]*)\]')
items=[]
for m in p.finditer(s):
 assert int(m[1])==len(items); d={}
 for v in m[2].split():
  h,n=v.split(':');n=int(n);assert h not in d;d[h]=n
 items.append(d)
assert len(items)==75
src=json.loads((root/'3837/out/producer.json').read_text())
scope=[]
for x in src:
 for q in x['queries']:
  scope.append(4+sum(20+len(('/'+x['name']).encode()) for r in q['ranges']))
assert len(scope)==len(items)
measure={}
for m in re.finditer(r'actual batch order=(\d+) width=(\d+) queries=75 ranges=5420 totalWire=(\d+) maxEnvelope=(\d+)',s):
 measure[int(m[1]),int(m[2])]=(int(m[3]),int(m[4]))
assert len(measure)==12
base=(measure[0,1][0]-sum(scope)-sum(n+36 for d in items for n in d.values()))
assert base%75==0
constant=base//75
assert constant>0
for order in (0,1):
 indices=list(range(75))
 if order:indices=indices[37:]+indices[:37]
 N=len(indices)
 # Exact union costs, no estimated locality or per-piece approximation.
 costs=[[0]*(N+1) for _ in range(N)]
 for i in range(N):
  seen={};sz=constant
  for j in range(i,N):
   k=indices[j];sz+=scope[k]
   for h,n in items[k].items():
    if h in seen:assert seen[h]==n
    else:seen[h]=n;sz+=n+36
   costs[i][j+1]=sz
 def assess(groups):return [sum(costs[a][b] for a,b in groups),max(costs[a][b] for a,b in groups),len(groups)]
 for w in (1,2,4,8,16,75):
  groups=[(i,min(N,i+w)) for i in range(0,N,w)]
  assert assess(groups)[:2]==list(measure[order,w]),(order,w,assess(groups),measure[order,w])
 result=[]
 for budget in (256<<10,320<<10,512<<10,768<<10,1<<20,2<<20,4<<20):
  if max(costs[i][i+1] for i in range(N))>budget:
   result.append(dict(budget=budget,minimum_single=max(costs[i][i+1] for i in range(N)),feasible=False));continue
  greedy=[];i=0
  while i<N:
   j=i+1
   while j<N and costs[i][j+1]<=budget:j+=1
   greedy.append((i,j));i=j
  # Offline dynamic optimum with arbitrary contiguous group boundaries;
  # cannot be an online promise when future scopes are not yet known.
  dp=[None]*(N+1);prev=[None]*(N+1);dp[0]=(0,0)
  for j in range(1,N+1):
   for i in range(j):
    if costs[i][j]>budget or dp[i] is None:continue
    v=(dp[i][0]+costs[i][j],dp[i][1]+1)
    if dp[j] is None or v<dp[j]:dp[j]=v;prev[j]=i
  optimum=[];j=N
  while j:
   i=prev[j];assert i is not None;optimum.append((i,j));j=i
  optimum.reverse();assert assess(optimum)[0]<=assess(greedy)[0]
  result.append(dict(budget=budget,feasible=True,greedy=assess(greedy),optimum=assess(optimum),greedy_groups=greedy,optimum_groups=optimum))
 print(json.dumps(dict(order=order,query_count=N,constant_group_bytes=constant,fixed_width_controls=6,results=result),sort_keys=True,separators=(',',':')))
