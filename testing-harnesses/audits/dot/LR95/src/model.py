#!/usr/bin/env python3
"""Synthetic paired shape sensitivity, not deployment measurements.

One shared content-identical transfer precedes all decode attempts.
A hedge repeats load/decode work, never an extra GET in this model.
Service costs and injected skew in ms.
"""
from random import Random
from statistics import median
from math import ceil
SEEDS=4800
SCENARIOS={
    "flat-index": (0.,0.,0.,0.,0.),
    "flat-fallback": (6.,0.,0.,0.,0.),
    "shared-delay": (6.,0.08,30.,0.,0.),
    "leader-delay-index": (0.,0.,0.,0.08,20.),
    "leader-delay-fallback": (6.,0.,0.,0.08,20.),
    "mixed": (6.,0.08,30.,0.08,20.),
}
POLICIES=[("no-hedge",None),("1ms",1.),("2ms",2.),("4ms",4.),("8ms",8.),("16ms",16.)]
def quant(v,p):
 return sorted(v)[ceil(len(v)*p)-1]
print("trace\tpolicy\tbursts\tmedian_ms\tp95_ms\tp99_ms\tmean_decodes\tforecast_only")
for scenario,(transfer,sp,sharedTail,lp,leaderTail) in SCENARIOS.items():
 rows=[]
 for i in range(SEEDS):
  r=Random(195300+i)
  common=transfer+(sharedTail if r.random()<sp else 0.)
  primary=0.85+r.random()*0.12+(leaderTail if r.random()<lp else 0.)
  secondary=0.85+r.random()*0.12+(leaderTail if r.random()<lp else 0.)
  ns=common+primary
  rows.append((common,ns,secondary))
 for name,k in POLICIES:
  observed=[]; decodes=0
  for common,first,second in rows:
   decodes+=1
   if k is not None and first>k:
    decodes+=1
    first=min(first,max(common,k)+second)
   observed.append(first)
  print(scenario,name,len(rows),f"{median(observed):.4f}",f"{quant(observed,.95):.4f}",f"{quant(observed,.99):.4f}",f"{decodes/len(rows):.4f}","yes",sep="\t")
