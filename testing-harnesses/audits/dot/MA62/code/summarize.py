import re,statistics as st,sys
from pathlib import Path
cl=sys.argv[1]
if cl=="scope":
    variants=("scope","scope-lazy")
elif cl=="report":
    variants=("report-features","report-scratch","report-both")
else: raise SystemExit("invalid family")
rx=re.compile(r"BenchmarkMA62(?:Scope|Report)/(\S+)\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op")
all={}
for i in range(1,5):
    for m in ("stock",*variants):
        for name,_,ns,mem,al in rx.findall(Path(f"raw/bench-{cl}-{m}-{i}.txt").read_text()):
            all[m,i,name]=float(ns),int(mem),int(al)
print("case\tvariant\tpairs\tstock_ns\tvariant_ns\tmedian_ratio\tmin_ratio\tmax_ratio\tstock_B\tvariant_B\tstock_allocs\tvariant_allocs")
for name in sorted({k[2] for k in all}):
    for m in variants:
        pairs=[(all["stock",i,name],all[m,i,name]) for i in range(1,5)]
        ratio=[b[0]/a[0] for a,b in pairs]
        vals=(name,m,len(pairs),st.median(a[0] for a,b in pairs),st.median(b[0] for a,b in pairs),
              *(round(x,4) for x in (st.median(ratio),min(ratio),max(ratio))),
              st.median(a[1] for a,b in pairs),st.median(b[1] for a,b in pairs),st.median(a[2] for a,b in pairs),st.median(b[2] for a,b in pairs))
        print(*vals,sep="\t")
