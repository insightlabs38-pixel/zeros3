#!/usr/bin/env python3
"""Independent GF(256) rank characterization of native documented generator geometry."""
from itertools import combinations
import json
from pathlib import Path
EXP=[1]
for _ in range(254):
 x=EXP[-1]<<1;EXP.append(x^0x11d if x>=256 else x)
LOG={v:i for i,v in enumerate(EXP)}
def mul(a,b):
 return 0 if not a or not b else EXP[(LOG[a]+LOG[b])%255]
def inv(a):return EXP[-LOG[a]%255]
def rank(rows,k):
 basis={}
 for row in rows:
  x=list(row)
  for i in range(k):
   if not x[i]:continue
   if i not in basis:
    z=inv(x[i]);basis[i]=[mul(v,z) for v in x];break
   z=x[i];x=[a^mul(z,b) for a,b in zip(x,basis[i])]
 return len(basis)
def native(k,m):
 return [[int(i==j) for j in range(k)] for i in range(k)]+[[EXP[(r*(k-1-j))%255] for j in range(k)] for r in range(m)]
def cauchy(k,m):
 return [[int(i==j) for j in range(k)] for i in range(k)]+[[inv(j^(k+r)) for j in range(k)] for r in range(m)]
results=[]
for k in range(1,17):
 for m in range(1,5):
  g=native(k,m);c=cauchy(k,m);singular=0;first=[];new_bad=0
  # Exactly m losses is sufficient to characterize all smaller losses if all k subsets invert.
  for loss in combinations(range(k+m),m):
   live=[j for j in range(k+m) if j not in loss]
   if rank([g[j] for j in live],k)!=k:
    singular+=1
    if len(first)<3:first.append(loss)
   if rank([c[j] for j in live],k)!=k:new_bad+=1
  results.append(dict(k=k,m=m,patterns=len(list(combinations(range(k+m),m))),native_singular=singular,first_losses=first,cauchy_singular=new_bad))
print(json.dumps(results,indent=2))
