"""sumlab.py FILE... [-v]: one line per run of the DF129 lab: storage while histories arrive and at the end, work, reads."""
import json,sys
v="-v" in sys.argv; M=1e6
runs=[]
for p in sys.argv[1:]:
    if p=="-v": continue
    for l in open(p):
        r=json.loads(l)
        if r["epoch"]==0: runs.append([])
        runs[-1].append(r)
print("%-14s %-7s %6s %6s %6s %6s | %6s %6s %5s | %5s %7s %7s"%("arm","scen","log","end","mean","peak","cpu s","wrMB","chg","ghost","readsum","readmax"))
for R in runs:
    l=R[-1]
    print("%-14s %-7s %6.1f %6.2f %6.2f %6.1f | %6.1f %6.1f %5d | %5.2f %7.0f %7.0f"%(l["arm"],l["scen"]+str(l["keep"]),l["logical"]/M,l["auth"]/M,sum(r["auth"] for r in R)/len(R)/M,max(r["peak"] for r in R)/M,sum(r["cpu"] for r in R),sum(r["wr"] for r in R)/M,sum(r["changes"] for r in R),sum(r["shape"]["ghost_bytes"] for r in R)/len(R)/M,sum(r.get("read_sum",0) for r in R)/len(R),max(r.get("read_max",0) for r in R)))
    if v:
        for r in R:
            print("   e%-2d in %5.1f log %6.1f ing %6.1f auth %6.2f plan %5.1f cpu %5.1f wr %5.1f chg %d sl %d ghost %s/%.2f reads %.0f max %.0f %s"%(r["epoch"],r["in"]/M,r["logical"]/M,r["auth_ingest"]/M,r["auth"]/M,r["plan"]/M,r["cpu"],r["wr"]/M,r["changes"],r["slices"],r["shape"].get("ghosts",0),r["shape"]["ghost_bytes"]/M,r.get("read_sum",0),r.get("read_max",0)," ".join(k.split("/",1)[1]+":"+f for k,f in sorted(r["forms"].items()))))
