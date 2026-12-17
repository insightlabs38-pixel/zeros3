import json,sys,statistics as st
def load(p):
    d={}
    for l in open(p):
        r=json.loads(l); d.setdefault(r["family"],[]).append(r)
    return d
b,c=load(sys.argv[1]),load(sys.argv[2])
def alloc(r): return sum(v["alloc"] for v in r["after_maint"]["classes"].values())
med=lambda xs: st.median(xs)
print("family\tobj\tallocB\tallocC\td%\tmcpuB\tmcpuC\tratio\tmwallB\tmwallC\tget50B\tget50C\tverify")
for f in b:
    if f not in c: continue
    X,Y=b[f],c[f]
    ab,ac=med([alloc(x) for x in X]),med([alloc(y) for y in Y])
    cb,cc=med([x["maint_cpu_s"] for x in X]),med([y["maint_cpu_s"] for y in Y])
    wb,wc=med([x["maint_wall_s"] for x in X]),med([y["maint_wall_s"] for y in Y])
    gb,gc=med([x["read_after_maint"]["get_p50_us"] for x in X]),med([y["read_after_maint"]["get_p50_us"] for y in Y])
    v=set(str(x["read_after_maint"].get("verify_deep")) for x in X+Y)
    allsame=len(set(alloc(x) for x in X))==1 and len(set(alloc(y) for y in Y))==1
    print(f"{f}\t{X[0]['objects']}\t{ab:.0f}\t{ac:.0f}\t{100*(ac-ab)/ab:+.2f}\t{cb:.2f}\t{cc:.2f}\t{cc/cb:.3f}\t{wb:.2f}\t{wc:.2f}\t{gb:.1f}\t{gc:.1f}\t{v} n={len(X)},{len(Y)} det={allsame}")
