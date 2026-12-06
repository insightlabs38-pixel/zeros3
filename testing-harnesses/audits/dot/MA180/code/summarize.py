#!/usr/bin/env python3
"""Join split-index baselines and single-index capsules from a native run."""
from pathlib import Path
import sys
groups={}
for line in Path(sys.argv[1]).read_text().splitlines():
 z=line.split()
 if not z or not z[0].startswith("MA180"): continue
 m,s,cap,a=z[:4]
 if m=="MA180ALL": k=12; seg,b,op,rd=z[4],z[6],z[8],z[9]
 if m=="MA180LIVE": k,seg,b,op,rd=int(z[4]),z[5],z[6],z[8],z[9]
 if m=="MA180GLOBAL": k,seg,b,op,rd=int(z[4]),z[5],z[6],z[7],z[8]
 groups.setdefault((s,int(cap),a,k),{})[m]=(seg,b,op,rd)
print("shape\tsegment_cap\tanchor\tkeep\tsegments\tsplit_B\tglobal_B\tsplit_data_opens\tglobal_data_opens\tpage_reads")
for key,g in sorted(groups.items()):
 x=g.get("MA180ALL",g.get("MA180LIVE"));y=g["MA180GLOBAL"]
 assert x[0]==y[0] and x[3]==y[3],(x,y)
 print(*key,x[0],x[1],y[1],x[2],y[2],x[3],sep="\t")
