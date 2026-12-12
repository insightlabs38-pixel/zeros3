"""Exact demand-only interval retention, capped honestly by state count."""
import csv, functools, json, random, sys
def next_uses(seq):
 last={};n=[None]*len(seq)
 for i in reversed(range(len(seq))):
  c=seq[i];n[i]=last.get(c);last[c]=i
 return n
def greedy(seq,lens,cap,size=False):
 future=next_uses(seq); kept={};used=reads=body=0
 for i,c in enumerate(seq):
  l=lens[c]
  if c not in kept:reads+=1;body+=l
  else:del kept[c];used-=l
  if future[i] is not None and l<=cap:
   kept[c]=future[i];used+=l
   while used>cap:
    v=max(kept,key=lambda x:(kept[x]-i)*(lens[x] if size else 1))
    del kept[v];used-=lens[v]
 return reads,body
def exact(seq,lens,cap,weighted,limit=8192):
 # States are sets of objects retained across the just-finished request.
 # Enumerate all capacity-valid ways to preserve the accessed object after
 # the request, plus bypass. Existing retention can remain unless space
 # is needed because unsolicited eviction cannot win.
 n=next_uses(seq);states={0:0};total=sum(lens[c] if weighted else 1 for c in seq)
 @functools.lru_cache(maxsize=50000)
 def used(m):
  return sum(lens[b.bit_length()-1] for b in bits(m))
 for i,c in enumerate(seq):
  bit=1<<c; y={};l=lens[c];benefit=l if weighted else 1
  for mask,value in states.items():
   value+=benefit if mask&bit else 0
   mask &= ~bit
   if value>y.get(mask,-1): y[mask]=value
   if n[i] is None or l>cap: continue
   if used(mask)+l<=cap:
    x=mask|bit
    if value>y.get(x,-1):y[x]=value
   else:
    sub=mask
    while True:
     if used(sub)+l<=cap:
      x=sub|bit
      if value>y.get(x,-1):y[x]=value
     if not sub:break
     sub=(sub-1)&mask
     if len(y)>limit:return None
  if len(y)>limit:return None
  states=y
 return total-max(states.values())
def bits(m):
 while m:
  bit=m&-m;yield bit;m^=bit
def brute(seq,lens,cap,weighted):
 intervals=[(i,j,lens[seq[i]]) for i,j in enumerate(next_uses(seq)) if j is not None]
 best=0
 for s in range(1<<len(intervals)):
  live=[0]*len(seq);value=0
  for i in range(len(intervals)):
   if (s>>i)&1:
    a,b,z=intervals[i];value+=z if weighted else 1
    for j in range(a,b):live[j]+=z
  if max(live,default=0)<=cap:best=max(best,value)
 return sum(lens[c] if weighted else 1 for c in seq)-best
def selftest():
 r=random.Random(736)
 for _ in range(80):
  seq=[r.randrange(4) for _ in range(9)]
  lens=[1+r.randrange(8) for _ in range(4)];cap=r.randrange(21)
  for w in (False,True):
   x=exact(seq,lens,cap,w)
   assert x==brute(seq,lens,cap,w)
   assert x<=greedy(seq,lens,cap)[w]
 for cap in range(5):
  seq=[0,2,1,3,2,1,0,3,2]
  assert exact(seq,[1]*4,cap,False)==greedy(seq,[1]*4,cap)[0]
def main(paths):
 selftest()
 w=csv.writer(sys.stdout,lineterminator="\n")
 w.writerow("fixture refs distinct capacity stock_reads stock_bytes size_reads size_bytes exact_reads exact_bytes".split())
 for p in paths:
  d=json.load(open(p));seq=d["Seq"];lens=d["Lens"]
  for row in d["Stock"]:
   cap=row["Budget"]
   g=greedy(seq,lens,cap)
   assert g==(row["Reads"],row["Bytes"])
   other=greedy(seq,lens,cap,True)
   # If every repeat already hit, cold reads establish optimality exactly.
   cold=(len(lens),sum(lens))
   a=cold[0] if g[0]==cold[0] else exact(seq,lens,cap,False)
   b=cold[1] if g[1]==cold[1] else exact(seq,lens,cap,True)
   assert a is None or a<=min(g[0],other[0])
   assert b is None or b<=min(g[1],other[1])
   w.writerow([p.rsplit("/",1)[-1].removesuffix(".json"),len(seq),len(lens),cap,*g,*other,a,b])
if __name__=='__main__': main(sys.argv[1:])
