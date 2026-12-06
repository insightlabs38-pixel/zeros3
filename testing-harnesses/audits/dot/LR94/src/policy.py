#!/usr/bin/env python3
"""Replay deterministic candidate selection against exact rows, not oracle leakage."""
from pathlib import Path
from statistics import median
import sys,json
models={
 "none":(0,0,False),
 "fixed6":(6,0,False),
 "fixed6+512":(6,512,False),
 "fixed6+2k":(6,2048,False),
 "fixed6+4k":(6,4096,False),
 "paired3-6+512":(6,512,True),
 "paired3-6+2k":(6,2048,True),
 "paired3-6+4k":(6,4096,True),
 "fixed3+2k":(3,2048,False),
 "fixed9+2k":(9,2048,False),
}
def packs(path):
 for line in Path(path).read_text().splitlines():
  if line.startswith("LR94MATRIX "):yield json.loads(line.split(" ",1)[1])
def eval_policy(r,name):
 k,margin,adaptive=models[name]
 orig=r["Original"]; simple=r["Expanded"]
 oracle=min(sum(v)+h for v,h in zip(r["Candidates"],r["Overhead"]) if v is not None)
 before=sum(r["Candidates"][orig])+r["Overhead"][orig]
 js=[i for i,d in enumerate(r["Candidates"]) if d is not None and i!=0]
 maxw=max(js,key=lambda i:r["Len"][i],default=0)
 prior=sorted(js,key=lambda j:-r["Nets"][j])
 finalists=list(dict.fromkeys([0,orig,*prior[:2],maxw]))
 ix=sorted(range(len(r["Sizes"])),key=r["Sizes"].__getitem__)
 touched=set()
 def sample(n):
  samples=[]
  N=len(ix); n=min(n,N)
  for s in range(n):
   lo,hi=s*N//n,(s+1)*N//n
   samples.append((ix[(lo+hi-1)//2],hi-lo))
  return samples
 def estimate(sample):
  for p,_ in sample:touched.add(p)
  return {j:r["Overhead"][j]+sum(r["Candidates"][j][i]*w for i,w in sample) for j in finalists}
 def pick(scores):
  return min(finalists,key=lambda j:scores[j])
 if not k:
  j=orig
 elif not adaptive:
  scores=estimate(sample(k)); top=pick(scores)
  j=top if scores[orig]-scores[top]>margin else orig
 else:
  coarse=estimate(sample(3)); one=pick(coarse)
  # Compare two disjoint-size summaries if coarse sees a plausible gain.
  # The guard is heuristic, not a calibrated confidence interval.
  j=orig
  if coarse[orig]-coarse[one]>margin//2:
   scores=estimate(sample(k)); two=pick(scores)
   if two==one and min(scores[orig]-scores[two],coarse[orig]-coarse[one])>margin:j=two
 after=sum(r["Candidates"][j])+r["Overhead"][j]
 full=sum(r["Sizes"])
 footprint=sum(r["Sizes"][i] for i in touched)
 t=(r["MinimaNS"]+sum(r["WholeNS"][i] for i in finalists))*footprint/full if full else 0
 assert after>=oracle
 return j,before,after,oracle,len(touched),footprint,t
print("receipt\tcase\tpolicy\tchosen\tcurrent_B\tactual_B\toracle_B\tsample_n\tsource_logical_B\tproportional_cost_ns")
for input in sys.argv[1:]:
 for r in packs(input):
  for m in models:
   vals=eval_policy(r,m)
   print(Path(input).stem,r["Name"],m,*vals[:-1],round(vals[-1]),sep="\t")
