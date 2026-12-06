"""Native same-target and Pareto matched-granularity physical pack comparisons."""
from collections import defaultdict
import csv, math, re,sys
from statistics import median

r=defaultdict(dict)
for line in open(sys.argv[1]):
    s=line.rstrip().split("\t")
    if s[0]!="PACK":continue
    if s[1]=="family":
        cols=s[1:]
        continue
    row=dict(zip(cols,s[1:]))
    row={k:int(v) if v.isdigit() else v for k,v in row.items()}
    r[row["family"]][row["plan"]]=row
kits=sorted(next(iter(r.values())))
new={"Google.Protobuf","Mono.Cecil","YamlDotNet"}
def g(vals):return math.exp(sum(map(math.log,vals))/len(vals))
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(("cohort","compare","plan","n","pack_geomean","min_pack","max_pack","disk_geomean","survivor_max","cold95_geomean","cold95_max","reads95_max","scoped_point_time_median","qualified_families","better_or_tied_page_families"))
for co in ("fit","unseen","all"):
    for cmp in ("target","pareto"):
        for p in kits:
            xs=[]
            match=re.search(r"-(\d+)$",p)
            if not match:continue
            for f,by in r.items():
                if co!="all" and (co=="unseen")!=(f in new) or p not in by:continue
                a=by[p];size=match.group(1)
                if cmp=="target":
                    peers=[v for k,v in by.items() if k in ("native-aligned-"+size,"native-fixed-"+size)]
                else:
                    peers=[v for k,v in by.items() if k.startswith(("native-aligned-","native-fixed-","native-stock-cdc")) and
                        v["latest_cold95_B"]<=1.05*a["latest_cold95_B"] and v["latest_cold95_reads"]<=a["latest_cold95_reads"]]
                if not peers:continue
                b=min(peers,key=lambda v:v["pack_B"])
                ratio=lambda k: a[k]/max(1,b[k])
                sizes,pg,sur,cr,rr,dt=map(ratio,("pack_B","pack_disk_B","survivor_B","latest_cold95_B","latest_cold95_reads","latest_point_us"))
                ok=sizes<=.97 and sur<=1.02 and cr<=1.05 and rr<=1
                xs.append((sizes,pg,sur,cr,rr,dt,ok,pg<=1))
            if not xs:continue
            pack,pg,sur,cr,rr,dt,ok,page=zip(*xs)
            w.writerow((co,cmp,p,len(xs),*(f"{v:.6f}" for v in (g(pack),min(pack),max(pack),g(pg),max(sur),g(cr),max(cr),max(rr),median(dt))),sum(ok),sum(page)))
