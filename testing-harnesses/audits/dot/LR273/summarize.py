#!/usr/bin/env python3
"""Count only observed ordinary packfile byte intervals, not hardware I/Os."""
from collections import defaultdict
from itertools import combinations
from pathlib import Path
import csv
import sys

p=Path(sys.argv[1])
events=defaultdict(lambda:defaultdict(list))
unknown=defaultdict(int)
totals=defaultdict(int)
for a in csv.DictReader(p.open(),delimiter="\t"):
   k=(a["cohort"],a["operation"],a["role"])
   i,n=int(a["off"]),int(a["n"])
   assert n>0
   totals[k]+=n
   if i<0: unknown[k]+=n
   else:events[k][a["pack"]].append((i,i+n))
def union(xx):
   out=[]
   for i,e in sorted(xx):
      if out and i<=out[-1][1]:out[-1]=(out[-1][0], max(e,out[-1][1]))
      else:out.append((i,e))
   return out
def length(items):
   return sum(e-i for z in items.values() for i,e in z)
def overlap(a,b):
   n=0
   for k in a.keys()&b.keys():
      x,y=a[k],b[k];i=j=0
      while i<len(x) and j<len(y):
         p=max(x[i][0],y[j][0]);z=min(x[i][1],y[j][1])
         n+=max(0,z-p)
         if x[i][1]<=y[j][1]:i+=1
         else:j+=1
   return n
def combine(ks):
   all=defaultdict(list)
   for k in ks:
      for f,v in events[k].items():all[f].extend(v)
   return {f:union(v) for f,v in all.items()}
print("view\tcohort\topA\troleA\topB\troleB\tAObservedB\tBObservedB\tAUnlocalizedB\tBUnlocalizedB\tAUniqueLocatedB\tBUniqueLocatedB\tOverlapLocatedB")
for cohort in sorted({k[0] for k in totals}):
   roles=sorted(k for k in totals if k[0]==cohort and k[1]=="deep-verify")
   for x,y in combinations(roles,2):
      a,b=combine([x]),combine([y])
      print("inside-deep",cohort,*x[1:],*y[1:],totals[x],totals[y],unknown[x],unknown[y],length(a),length(b),overlap(a,b),sep="\t")
   ops=sorted({k[1] for k in totals if k[0]==cohort})
   for x,y in combinations(ops,2):
      s=[k for k in totals if k[:2]==(cohort,x)];t=[k for k in totals if k[:2]==(cohort,y)]
      a,b=combine(s),combine(t)
      print("across-ops",cohort,x,"*",y,"*",sum(totals[k] for k in s),sum(totals[k] for k in t),sum(unknown[k] for k in s),sum(unknown[k] for k in t),length(a),length(b),overlap(a,b),sep="\t")
