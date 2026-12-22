# sum.py READS: per object and lane, new/cdc and aa/cdc of the median latency, their geometric means, CPU totals
import sys, math, collections
g=collections.defaultdict(list); cpu={}
for l in open(sys.argv[1]):
    f=l.rstrip("\n").split("\t")
    if f[0]=="conc": print(l.rstrip()); continue
    if len(f)<4 or f[2]=="key": continue
    if f[2]=="total": cpu[f[0],f[3]]=f[4]+" "+f[5]; continue
    w=3 if f[1]=="range" else 2; m=[float(f[4+w*i+1]) for i in range(3)]
    g[f[0]].append((f[2],m[2]/m[0],m[1]/m[0],m[0],m[2]))
gm=lambda x: math.exp(sum(map(math.log,x))/len(x))
for k,v in g.items():
    print(f"{k}: new/chunks {gm([x[1] for x in v]):.2f}  a/a {gm([x[2] for x in v]):.2f}  cpu", {a:cpu.get((k,a)) for a in ("cdc","aa","new")})
    print("   "+"  ".join(f"{n.removesuffix('.v0')} {r:.2f} ({c:.2f}>{e:.2f}ms)" for n,r,_,c,e in v))
