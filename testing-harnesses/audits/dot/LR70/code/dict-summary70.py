"""Ratios for the physical preset dictionary cap and residency ablation."""
from collections import defaultdict
import csv, math, sys
packs=defaultdict(dict)
warm=defaultdict(dict)
for line in open(sys.argv[1]):
    row=line.rstrip().split("\t")
    if row[0]=="PACK" and row[1]=="family":
        h=row[1:];continue
    if row[0]=="PACK":
        d=dict(zip(h,row[1:]));packs[d["family"]][d["plan"]]=d
    if row[0]=="WARM":
        warm[row[1]][row[2]]=list(map(int,row[3:]))
g=lambda v:math.exp(sum(map(math.log,v))/len(v))
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(("plan","families","history_pack_geomean","survivor_geomean","survivor_max","cold95_bytes","warm95_bytes","max_cold95_reads","max_warm95_reads","max_resident_dict_B"))
for k in sorted(next(iter(packs.values()))):
    if not k.startswith("d"):continue
    b="native-aligned-"+k.rsplit("-",1)[1]
    lanes=[]
    for f,row in packs.items():
        a,s=row[k],row[b];r=warm[f][k];z=warm[f][b]
        lanes.append((int(a["pack_B"])/int(s["pack_B"]),int(a["survivor_B"])/int(s["survivor_B"]),
                      r[0]/z[0],r[2]/z[0],r[1],r[3],r[5]))
    p,sv,c,m,rc,rm,d=zip(*lanes)
    w.writerow((k,len(lanes),*(f"{v:.6f}" for v in (g(p),g(sv),max(sv),g(c),g(m))),max(rc),max(rm),max(d)))
