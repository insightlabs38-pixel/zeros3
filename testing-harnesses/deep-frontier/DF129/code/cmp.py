"""cmp.py DIR BASE ARM...: arms against BASE per cell (scenario-family): end and mean authoritative MB, writes, CPU, reads."""
import json,sys,glob,os,math,collections
d,arms=sys.argv[1],sys.argv[2:]
est=lambda v:v[1]*1.0+v[2]*1.5+v[3]*3.0+v[4]*30+v[7]*100+v[5]*.06 # ms of a first whole read from its work (modelfit2.py)
def load(a):
    m={}
    for p in glob.glob(f"{d}/{a}-*.jsonl"):
        R=[json.loads(l) for l in open(p)]
        if R: m[os.path.basename(p)[len(a)+1:-6]]=dict(end=R[-1]["auth"],mean=sum(r["auth"] for r in R)/len(R),wr=sum(r["wr"] for r in R),n=len(R),cpu=sum(r["cpu"] for r in R),chg=sum(r["changes"] for r in R),rs=sum(est(v) for r in R for v in r.get("model",{}).values()),rm=max([est(v) for r in R for v in r.get("model",{}).values()] or [0]),peak=max(r["peak"] for r in R))
    return m
D={a:load(a) for a in arms}; b=D[arms[0]]
print("%-28s %8s %8s %7s %6s %5s %7s %6s"%("cell "+arms[0],"endMB","meanMB","wrMB","cpu","chg","reads","rmax"),"".join(" | %-39s"%a for a in arms[1:]))
tot=collections.defaultdict(list)
for c in sorted(b):
    x=b[c]; line="%-28s %8.2f %8.2f %7.1f %6.1f %5d %7.0f %6.0f"%(c,x["end"]/1e6,x["mean"]/1e6,x["wr"]/1e6,x["cpu"],x["chg"],x["rs"],x["rm"])
    for a in arms[1:]:
        y=D[a].get(c)
        if not y or y['n']!=x['n']: line+=" | %-39s"%"-"; continue
        q=[y[k]/max(x[k],1e-9) if x[k] else 1 for k in("end","mean","wr","cpu","rs","rm")]
        tot[a].append(q); line+=" | "+" ".join("%5.2f"%v for v in q)+"    "
    print(line)
for a in arms[1:]:
    q=tot[a]; q and print("geomean",a," ".join("%s %.3f"%(k,math.exp(sum(math.log(max(z[i],1e-9)) for z in q)/len(q))) for i,k in enumerate(("end","mean","wr","cpu","reads","rmax"))))
