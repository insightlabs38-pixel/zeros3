"""Offline healthy-source byte scheduling from 1138 inventory, no transport."""
import re,sys,itertools,statistics
from collections import defaultdict

def read(p):
 groups={};name=None
 for line in open(p):
  if "=== RUN" in line and "TestBacklogCKPeer1138/" in line:
   name=line.split("/")[-1].strip();groups[name]=[]
  m=re.search(r"inventory_bytes=(\d+) peer1=(\w+) peer2=(\w+)",line)
  if m:
   n,a,b=m.groups();groups[name].append((int(n),(0,)+( (1,) if a=="true" else ())+( (2,) if b=="true" else ())))
 return groups

def lower(rows,rate):
 # Relaxation of restricted-machine assignment: restricted subsets must fit.
 return max(sum(n for n,eligible in rows if set(eligible)<=set(sub))/sum(rate[i] for i in sub)
            for r in range(1,4) for sub in itertools.combinations(range(3),r))

def assign(rows,rate,mode):
 load=[0]*3
 if mode=="origin":return [sum(n for n,_ in rows),0,0]
 if mode=="scarce_lpt":rows=sorted(rows,key=lambda x:(len(x[1]),-x[0]))
 elif mode=="lpt":rows=sorted(rows,key=lambda x:-x[0])
 for n,eligible in rows:
  if mode=="offload":
   peers=tuple(i for i in eligible if i)
   k=min(peers,key=lambda i:load[i]) if peers else 0
  else:
   k=min(eligible,key=lambda i:((load[i]+n)/rate[i],i))
  load[k]+=n
 return load

if __name__=="__main__":
 for name,rows in read(sys.argv[1]).items():
  if not rows:continue
  for rate in ((100,100,100),(100,50,200),(100,20,100),(100,10,10),(20,100,100)):
   lb=max(lower(rows,rate),max(min(n/rate[i] for i in e) for n,e in rows))
   for mode in ("origin","offload","earliest","lpt","scarce_lpt"):
    l=assign(rows,rate,mode);t=max(l[i]/rate[i] for i in range(3))
    assert sum(l)==sum(n for n,_ in rows) and t>=lb-1e-9
    print(name,"rates",rate,"mode",mode,"bytes",l,"origin_fraction",round(l[0]/sum(l),4),"normalized_makespan",round(t/lb,4))
