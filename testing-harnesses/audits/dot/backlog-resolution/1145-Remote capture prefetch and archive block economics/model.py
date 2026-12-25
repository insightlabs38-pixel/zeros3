"""Offline ideal future-demand prefetch over native capture archive record trace."""
import sys,re,collections
def read(path):
 out=collections.defaultdict(list)
 for l in open(path):
  m=re.search(r'capture1144 trace=(\S+) order=(\d+) sum=([0-9a-f]{64}) bytes=(\d+)',l)
  if m:
   name,i,k,n=m.groups();out[name].append((int(i),k,int(n)))
 return {k:[(x,y) for _,x,y in sorted(v)] for k,v in out.items()}

def model(rows,lookahead,budget,maxbatch=4<<20):
 cache=collections.OrderedDict();resident=peak=total=requests=miss=0
 for i,(k,n) in enumerate(rows):
  if k in cache:
   cache.move_to_end(k);continue
  miss+=1;requests+=1
  batch=collections.OrderedDict([(k,n)]);cost=n
  for x,z in rows[i+1:i+lookahead]:
   if x in cache or x in batch:continue
   if cost+z>min(budget,maxbatch):break
   batch[x]=z;cost+=z
  total+=cost
  # The demanded record is consumed now; keep prefetched future records if possible.
  for x,z in batch.items():
   if z>budget:continue
   while resident+z>budget and cache:
    _,old=cache.popitem(last=False);resident-=old
   cache[x]=z;resident+=z
   peak=max(peak,resident)
 assert peak<=budget
 return requests,total,peak,miss

if __name__=='__main__':
 groups=read(sys.argv[1])
 assert groups
 for name,rows in groups.items():
  unique=sum(dict(rows).values())
  for budget in (1<<20,4<<20,8<<20):
   for look in (1,4,16,64):
    r,b,p,m=model(rows,look,budget)
    assert b>=unique
    # Sequential modeled batches, not parallel traffic or real latency.
    simulated_ms=20*r+b*8/100000
    print(name,'records',len(rows),'unique_bytes',unique,'lookahead',look,'budget',budget,'batches',r,'fetched',b,'peak_cache',p,'amp',round(b/unique,4) if unique else 0,'serialized_model_ms',round(simulated_ms,3))
