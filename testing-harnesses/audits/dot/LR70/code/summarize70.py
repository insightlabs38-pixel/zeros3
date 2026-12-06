"""Compare same decoded-frame scale and enforce independent family confirmation."""
import csv, math, re, sys
from collections import defaultdict
from statistics import median
P=sys.argv[1]
devset={x.strip() for x in open(sys.argv[2])} if len(sys.argv)>2 else set()
raw=defaultdict(dict)
heap={}
fields={}
for l in open(P):
    a=l.rstrip().split("\t")
    k=a[0]
    if k not in ("HEAP","MATRIX") or len(a)<4:continue
    if a[1]=="file":fields[k]=a[1:];continue
    x=dict(zip(fields[k],a[1:]))
    if k=="HEAP":
        heap[x["file"]]=x
        continue
    x = {k:int(v) if v.isdigit() else v for k,v in x.items()}
    raw[x["file"]][x["plan"]]=x

def g(x):return math.exp(sum(map(math.log,x))/len(x)) if x else float('nan')
def family(x):return re.sub(r'-\d+\.\d+\.\d+\.dll$','',x)
def ver(x):return tuple(map(int,m.groups())) if (m:=re.search(r'-(\d+)\.(\d+)\.(\d+)\.dll$',x)) else (0,0,0)
hist=defaultdict(list)
for f in raw:hist[family(f)].append(f)
newest = {max(fs, key=ver) for fs in hist.values()}
header=["cohort","plan","n","wire_geomean","cold95_geomean","min_wire","max_wire","max_cold","strict_rows","decode_median","encode_median"]
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(header)
for cohort in ("all","fit-old","held-newest","unseen-families"):
    lane=defaultdict(list)
    for f,rs in raw.items():
        if cohort=="held-newest" and (f not in newest or f in devset):continue
        if cohort=="fit-old" and (f in newest or f in devset):continue
        if cohort=="unseen-families" and f not in devset:continue
        for plan,r in rs.items():
            if plan.startswith("whole-"):base="whole-zlib"
            elif '-' in plan:
                _,n=plan.split("-",1)
                choices=[rs.get("aligned-"+n),rs.get("fixed-"+n)]
                choices=[x for x in choices if x and x["get_p95_frames"]<=r["get_p95_frames"] and x["get_p95_B"]<=1.05*r["get_p95_B"]]
                # Always include same geometry plain aligned as a conservative reference.
                b=rs.get("aligned-"+n)
                if b and b not in choices:choices.append(b)
                base=min(choices,key=lambda x:x["wire_B"])["plan"] if choices else ""
            else:
                continue
            if base not in rs:continue
            b=rs[base]
            p95=r["get_p95_B"]/b["get_p95_B"]
            wire=r["wire_B"]/b["wire_B"]
            ok=wire<=.97 and p95<=1.05 and r["get_p95_frames"]<=b["get_p95_frames"]
            lane[plan].append((wire,p95,ok,r["decode_us"]/max(1,b["decode_us"]),r["encode_us"]/max(1,b["encode_us"])))
    for k,vals in sorted(lane.items()):
        bs,cs,ok,de,en=zip(*vals)
        w.writerow((cohort,k,len(vals),f"{g(bs):.5f}",f"{g(cs):.5f}",f"{min(bs):.5f}",f"{max(bs):.5f}",f"{max(cs):.5f}",sum(ok),f"{median(de):.4f}",f"{median(en):.4f}"))
