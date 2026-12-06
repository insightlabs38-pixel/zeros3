"""Exact row/old-ID summaries and spatial cost ratios on same restart rows."""
from collections import defaultdict
from statistics import median
import csv, math, sys
points=defaultdict(dict)
matches=[]
for l in open(sys.argv[1]):
    a=l.rstrip().split("\t")
    if a[0]=="MATCH" and a[1]!="family": matches.append(a[1:])
    if a[0]!="TRIAL": continue
    if a[1]=="family":
        fields=a[1:]
        continue
    x=dict(zip(fields,a[1:]))
    for k,v in x.items():
        try: x[k]=int(v)
        except ValueError: pass
    points[x["family"],x["basis"],x["target"],x["frame_rows"]][x["mode"]]=x

g=lambda v:math.exp(sum(map(math.log,v))/len(v)) if v else float("nan")
stats=defaultdict(list)
for (_,basis,_,frames),d in sorted(points.items()):
    if "absolute" not in d or "delta" not in d: continue
    baseline=min((d["absolute"],d["delta"]),key=lambda v:v["archive_B"])
    for m,x in d.items():
        r=x["archive_B"]/baseline["archive_B"]
        read=x["cold95_B"]/baseline["cold95_B"] if x["cold95_B"]>0 else None
        requests=x["cold95_reads"] if read else None
        survivor=(x["archive_B"]+x["pay_basis_whole_B"])/baseline["archive_B"]
        stats[frames,basis,m].append((r,read,survivor,requests,x["unpacked_mapping_B"]))
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(("frame_rows","basis","mode","pairs","archive_geom","archive_min","cold95_geom","cold95_max_requests","full_basis_survivor_geom","eligible_cells","median_raw_map_B"))
for (fr,b,m),j in sorted(stats.items()):
    r,rd,s,req,mp=zip(*j)
    q=[x for x in rd if x]
    w.writerow((fr,b,m,len(r),g(r),min(r),g(q),max(x or 0 for x in req),g(s),sum(a<=.97 and bool(c) and c<=1.05 and d<=1.02 and p==1 for a,c,d,p in zip(r,rd,s,req)),median(mp)))
if len(sys.argv)>2:
    with open(sys.argv[2],"w") as z:
        w=csv.writer(z,delimiter="\t",lineterminator="\n");w.writerow(("basis","pairs","rows","unique_semantic_matches","duplicate_excluded","same_row","nonzero","native_exact","native_varint_B"))
        for b in ("previous","oldest"):
            q=[a for a in matches if a[1]==b]
            if q:w.writerow((b,len(q),*map(sum,zip(*[list(map(int,x[4:])) for x in q]))))
