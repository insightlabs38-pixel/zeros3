# score.py FILE [BASE NEW] [-k]: per mode, geometric mean over objects of the per-object median; per object with -k
import json,sys,statistics as st,math
from collections import defaultdict
a=[x for x in sys.argv[1:] if x!="-k"]; per="-k" in sys.argv
R=[json.loads(l) for l in open(a[0])]
arms=a[1:] or list(dict.fromkeys(r["arm"] for r in R))
def pct(v,q): v=sorted(v); return v[min(len(v)-1,int(q*len(v)))]
modes=[m for m in dict.fromkeys(r["mode"] for r in R) if m!="warmup"]
for m in modes:
    g=defaultdict(lambda: defaultdict(list))
    for r in R:
        if r["mode"]==m: g[r.get("key","pass%s"%r.get("pass"))+("@%d"%r["off"] if m[0]=="r" else "")][r["arm"]].append(r)
    if m.startswith("conc"):
        for p,v in g.items():
            for x in arms:
                q=v[x]; print(f"{m:8} {p} {x:8} MB/s {st.median(r['bytes']/1e3/r['wall_ms'] for r in q):7.0f} cpu_ms {st.median(r['cpu_ms'] for r in q):7.0f} p50 {st.median(r['p50'] for r in q):6.1f} p90 {st.median(r['p90'] for r in q):6.1f} max {st.median(r['max'] for r in q):7.1f} hwm {max(r['hwm'] for r in q)/1e6:5.0f}")
        continue
    if m.startswith("fg"):
        for x in arms:
            q=g["passNone"][x]; print(f"{m:8} {x:8} whole MB/s {st.median(r['bytes']/1e3/r['wall_ms'] for r in q):6.0f} | 4 KiB ms "+" ".join(f"{k} {st.median(r[k] for r in q):.2f}" for k in ("p50","p90","p99","max"))+f" | rounds {len(q)} p99 "+" ".join("%.1f"%r["p99"] for r in q))
        continue
    F=("ms","ttfb_ms","cpu_ms"); med={x:{f:{k:st.median(r[f] for r in v[x]) for k,v in g.items() if v[x]} for f in F} for x in arms}
    for x in arms:
        t=list(med[x]["ms"].values()); 
        print(f"{m:10} {x:8} n {len(t):3} sum_ms {sum(t):8.0f} p50 {pct(t,.5):7.1f} p90 {pct(t,.9):7.1f} max {max(t):7.1f} | ttfb p50 {pct(list(med[x]['ttfb_ms'].values()),.5):6.1f} max {max(med[x]['ttfb_ms'].values()):6.1f} | cpu_ms {sum(med[x]['cpu_ms'].values()):8.0f} | hwm {max(r['hwm'] for v in g.values() for r in v[x])/1e6:5.0f}")
    if len(arms)>1:
        b=arms[0]
        for x in arms[1:]:
            print(f"{m:10} {x}/{b} "+" ".join(f"{f} {math.exp(st.mean(math.log(max(med[x][f][k],1e-3)/max(med[b][f][k],1e-3)) for k in med[b][f])):.2f}x" for f in F))
    if per:
        for k in sorted(g):
            print("   %-34s"%k+"  ".join(f"{x} {med[x]['ms'][k]:7.1f}/{med[x]['ttfb_ms'][k]:5.1f}/{med[x]['cpu_ms'][k]:6.0f}" for x in arms))
