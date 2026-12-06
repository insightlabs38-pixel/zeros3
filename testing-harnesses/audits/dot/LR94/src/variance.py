#!/usr/bin/env python3
"""Fixed-population randomization stress, not model-training accuracy."""
from pathlib import Path
from statistics import median
from random import Random
import json,sys
def cases(path):
 for line in Path(path).read_text().splitlines():
  if line.startswith("LR94MATRIX "):yield json.loads(line.split(" ",1)[1])
print("receipt\tcase\twidth\tmargin_B\tseeds\tregr_count\tmedian_saved_B\tp05_B\tp95_B\tdeterministic_certs")
for path in sys.argv[1:]:
 for r in cases(path):
  cand=r["Candidates"]; sizes=r["Sizes"]; fixed=r["Overhead"]; base=r["Original"]
  ix=sorted(range(len(sizes)),key=sizes.__getitem__)
  N=len(ix)
  others=[j for j,c in enumerate(cand) if c is not None and j!=0]
  prior=sorted(others,key=lambda j:-r["Nets"][j])
  widest=max(others,key=lambda j:r["Len"][j],default=0)
  chosen=list(dict.fromkeys([base,0,*prior[:2],widest]))
  true_cost=lambda j:sum(cand[j])+fixed[j]
  for k in (3,6,9):
   for margin in (0,2048):
    n=min(k,N); res=[]; certified=0
    for seed in range(160):
     rr=Random(194019+seed)
     blocks=[ix[i*N//n:(i+1)*N//n] for i in range(n)]
     sampled=[rr.choice(b) for b in blocks]
     observed= {j:fixed[j]+sum(cand[j][i] for i in sampled) for j in chosen}
     ceiling=sum(sizes[i] for i in ix if i not in sampled)
     est={j:fixed[j]+sum(cand[j][i]*len(b) for i,b in zip(sampled,blocks)) for j in chosen}
     top=min(chosen,key=lambda j:est[j])
     winner=top if est[base]-est[top]>margin else base
     if all(observed[winner]+ceiling<=observed[j] for j in chosen if j!=winner):certified+=1
     res.append(true_cost(base)-true_cost(winner))
    q=sorted(res)
    print(Path(path).stem,r["Name"],k,margin,len(q),sum(j<0 for j in q),median(q),q[8],q[151],certified,sep="\t")
