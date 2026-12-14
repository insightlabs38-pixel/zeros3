"""Two-CPU toy scheduler for fixed offered introspection/foreground work."""
from collections import deque
from heapq import heappop,heappush
from random import Random
from statistics import median
import json,math

def simulation(jobs,cap,quantum):
 pending=deque(jobs)
 query=deque()
 ready=deque()
 cpu=[]
 finished=[]
 occupied_queries=0
 t=0.; sequence=0
 while pending or query or ready or cpu:
    while pending and pending[0][0]<=t:
      start,work,kind=pending.popleft()
      (query if kind=='query' else ready).append((start,work,kind))
    while cpu and cpu[0][0]<=t:
      _,_,start,rest,kind=heappop(cpu)
      if rest<=1e-12:
        finished.append((kind,t-start))
        if kind=='query':occupied_queries-=1
      else:
        ready.append((start,rest,kind))
    while query and occupied_queries<cap:
      ready.append(query.popleft());occupied_queries+=1
    while ready and len(cpu)<2:
      start,left,kind=ready.popleft()
      sl=min(left,quantum) if quantum else left
      sequence+=1
      heappush(cpu,(t+sl,sequence,start,left-sl,kind))
    events=[]
    if cpu:events.append(cpu[0][0])
    if pending:events.append(pending[0][0])
    if not events:break
    t=min(events)
 assert len(finished)==len(jobs)
 p=lambda m:sorted(m)[math.ceil(.95*len(m))-1]
 return {'get_p95_ms':p([w for k,w in finished if k=='get']),
         'query_p95_ms':p([w for k,w in finished if k=='query']),'makespan_ms':t}

out={}
for quantum in (0,2):
 for pace in (.15,1.,4.):
  data=[]
  for seed in range(24):
    rng=Random(83601+seed)
    jobs=sorted([(0.,rng.uniform(15,45),'query') for _ in range(4)]
                +[(.1+i*pace,rng.uniform(.12,.50),'get') for i in range(48)])
    a=simulation(jobs,2,quantum);b=simulation(jobs,1,quantum)
    data.append({k:b[k]/a[k] for k in a})
  out[f'quantum={quantum} pace={pace}']={k:median(x[k] for x in data) for k in data[0]}
print(json.dumps(out,indent=2))
