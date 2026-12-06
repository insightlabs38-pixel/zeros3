"""Fair cost curves over physical histories and equal 4 KiB requested windows."""
import collections,csv,math,sys
data=collections.defaultdict(dict)
for f in sys.argv[1:]:
 for l in open(f):
    a=l.rstrip().split("\t")
    if a[0]!="BOUND":continue
    if a[1]=="family":
        h=a[1:];continue
    r={k:int(x) if x.isdigit() else x for k,x in zip(h,a[1:])}
    data[r["family"]][r["mode"]]=r
bases=("typed-4096","typed-8192","fixed-4096")
fit={"Microsoft.CodeAnalysis.Common","FSharp.Core","ILRepack","Newtonsoft.Json"}
def g(xs):return math.exp(sum(map(math.log,xs))/len(xs))
writer=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
writer.writerow(("cohort","mode","profile_baseline","n","pack_geomean","pack_min","pack_max",
                 "latest_geomean","latest_max","read95_geomean","read95_max","requests95_max",
                 "forward_pass","strict_qualify","cold_readable_families","all_families"))
for label in ("fit","fresh-other","all"):
    s=collections.defaultdict(list)
    n=len([x for x in data if not x.startswith("@") and (label=="all" or (x in fit)==(label=="fit"))])
    for family,x in sorted(data.items()):
        if family.startswith("@") or label!="all" and (family in fit)!=(label=="fit"): continue
        for mode,row in x.items():
            if mode in bases:continue
            for key in ("typed","comparable"):
                if key=="typed":opts=[x["typed-4096"]] if "typed-4096" in x else []
                else:opts=[x[k] for k in bases if k in x and x[k]["cold4k_p95_B"]<=1.05*row["cold4k_p95_B"]
                           and x[k]["cold4k_p95_reads"]<=row["cold4k_p95_reads"]]
                if not opts: continue
                win=min(opts,key=lambda r:r["pack_B"])
                a,b,c,d=[row[k]/max(1,win[k]) for k in ("pack_B","survivor_B","cold4k_p95_B","cold4k_p95_reads")]
                f=c<=1.05 and d<=1 and b<=1.02
                s[mode,key].append((a,b,c,d,f,f and a<=.97))
    for (mode,k),rows in sorted(s.items()):
        ra,rb,rc,rd,forward,q=zip(*rows)
        writer.writerow((label,mode,k,len(rows),*(f"{z:.6f}" for z in (g(ra),min(ra),max(ra),g(rb),max(rb),g(rc),max(rc),max(rd))),
                         sum(forward),sum(q),len(rows),n))
