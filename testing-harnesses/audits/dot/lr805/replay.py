#!/usr/bin/env python3
"""Two predeclared, causally observable retention cohort admission gates."""
import csv
from pathlib import Path
import sys

sys.path.insert(0,str(Path(__file__).resolve().parent.parent/"lr802"))
from placement import experiment,read_history,scenarios,MIB

measures=("rewritten","final","peak","roots_packs")
indices=(1,3,5,7)
refs=Path("lr803/tmp")
rows=[]
for who in ("curl","libarchive"):
 for mode in ("true","false","tree"):
  previous={}
  for p0 in csv.DictReader(open("lr803/raw/"+who+"-"+mode+"-stored.csv")):
   previous[p0["scenario"],int(p0["target"]),int(p0["rewrite_cap"]),int(p0["head_cap"]),p0["policy"],int(p0["streams"])]=p0
  sizes,v=read_history([refs/f"{who}-{i}-{mode}-stored.refs" for i in range(6)])
  for lane,ar in scenarios(v):
   for t in (MIB,4*MIB,8*MIB):
    for cap in (t,4*t):
     for h in (t,3*t):
      policy={"fifo":experiment(sizes,ar,t,cap,h,"fifo",1,80)}
      for p in ("fixed","online","unique","evidence"):
       policy[p]=experiment(sizes,ar,t,cap,h,p,2,80)
      for p,cur in policy.items():
       base=policy["fifo"]
       assert base[4]==cur[4] and cur[6]<=h
       if p in ("fifo","fixed","online"):
        old=previous[lane,t,cap,h,p,1 if p=="fifo" else 2]
        assert tuple(int(old[n]) for n in ("initial","rewritten","reclaimed","final","live","peak","open_peak","roots_packs","packs"))==cur
       deltas=tuple(cur[i]-base[i] for i in indices)
       rows.append((who,mode,lane,t,cap,h,p,*[cur[i] for i in indices],*deltas))
      if lane=="ordinary":
       assert policy["fifo"]==policy["unique"]==policy["evidence"]
out=csv.writer(sys.stdout,lineterminator="\n")
out.writerow(["corpus","mode","lane","target","rewrite_cap","head_cap","policy",*measures,*["d_"+x for x in measures]])
out.writerows(rows)
