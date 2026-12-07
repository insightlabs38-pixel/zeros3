#!/usr/bin/env python3
"""Dependency model for bounded ingest batches; no Go runtime/CPU affinity model."""
from collections import defaultdict
import heapq, statistics, sys

def profile(path):
    rows=defaultdict(list)
    for line in open(path):
        if line.startswith('LR166 '):
            _,f,n,rep,stage,count,cuts,ns=line.split()
            rows[int(f),int(stage)].append(int(ns)/(int(count)*int(n)/(512*1024)))
    return {k:int(statistics.median(v)) for k,v in rows.items()}

def model(N,P,buf,stage,writer,fused,digest_priority):
    acts=("r","c","h","w") if fused else ("r","c","s","m","w")
    weights={k:stage[i] for i,k in enumerate("rsmc")}
    weights["h"]=weights["s"]+weights["m"];weights["w"]=writer
    prereq={};nexts=defaultdict(list)
    for b in range(N):
        for kind in acts:
            after = [] if kind=="r" else [(b,"r")]
            if b>0 and kind in ("r","s","m","h","w"):after.append((b-1,kind))
            if kind=="r" and b>=buf:after += [(b-buf,k) for k in acts if k!="r"]
            if kind=="w":after.append((b,"c"))
            k=(b,kind);prereq[k]=len(after)
            for q in after:nexts[q].append(k)
    ready={k for k,v in prereq.items() if v==0}
    waiting=[];running=defaultdict(int);cpu=0;now=0;retired=0
    order=("s","m","h","c","r","w") if digest_priority else ("r","c","s","m","h","w")
    while retired<len(prereq):
        for b,k in sorted(ready,key=lambda x:(x[0],order.index(x[1]))):
            if k!="w" and cpu>=P or k=="c" and running[k]>=2:continue
            ready.remove((b,k));running[k]+=1
            if k!="w":cpu+=1
            heapq.heappush(waiting,(now+weights[k],b,k))
        if not waiting:raise RuntimeError("dead schedule")
        now=waiting[0][0]
        while waiting and waiting[0][0]==now:
            _,b,k=heapq.heappop(waiting);running[k]-=1
            retired+=1
            if k!="w":cpu-=1
            for v in nexts[b,k]:
                prereq[v]-=1
                if prereq[v]==0:ready.add(v)
    return now

if __name__=="__main__":
    w=profile(sys.argv[1])
    print("family,core,buffers,sink_ns,digest_priority,separate_ns,fused_ns,fused_over_separate")
    for f in range(3):
      a=[w[f,i] for i in range(4)]
      for p in (1,2,4):
       for buf in (2,6,16):
        for sink in (100,100000,500000):
         for pr in (0,1):
          x=model(64,p,buf,a,sink,False,pr)
          y=model(64,p,buf,a,sink,True,pr)
          print(f,p,buf,sink,pr,x,y,round(y/x,6),sep=",")
