#!/usr/bin/env python3
"""One-stage lists choose by size only, never use the cheap rank or incumbent."""
import sys
from pathlib import Path
from statistics import median
import json
print("receipt\tcase\tmethod\tactual_B\tbaseline_B\toracle_B\tsampled_B\tsample_pairs")
for path in map(Path,sys.argv[1:]):
 for line in path.read_text().splitlines():
  if not line.startswith("LR94MATRIX "):continue
  r=json.loads(line.split(" ",1)[1]); M=r["Candidates"]; h=r["Overhead"]
  ids=[j for j,v in enumerate(M) if v is not None]
  new=[j for j in ids if j>1]
  n=len(r["Sizes"]); ix=sorted(range(n),key=r["Sizes"].__getitem__)
  true=lambda j:sum(M[j])+h[j]
  b=true(r["Original"]); oracle=min(map(true,ids))
  def sizeq(k):
   return min(new,key=lambda j:abs(r["Len"][j]-k)) if new else 0
  wide=max(new,key=lambda j:r["Len"][j]) if new else 0
  for name,k,trial in (("anchors3",3,[0,1,sizeq(16<<10),sizeq(32<<10),wide]),
                       ("anchors6",6,[0,1,sizeq(16<<10),sizeq(32<<10),wide]),
                       ("anchors9",9,[0,1,sizeq(16<<10),sizeq(32<<10),wide]),
                       ("all6",6,ids),("all9",9,ids)):
   k=min(n,k)
   lease=[(ix[(a+b-1)//2],b-a) for a,b in [(s*n//k,(s+1)*n//k) for s in range(k)]]
   finalists=[j for j in dict.fromkeys(trial) if M[j] is not None]
   score=lambda j:h[j]+sum(w*M[j][i] for i,w in lease)
   winner=min(finalists,key=score)
   mem=sum(r["Sizes"][i] for i,_ in lease)
   print(path.stem,r["Name"],name,true(winner),b,oracle,mem,k*len(finalists),sep="\t")
