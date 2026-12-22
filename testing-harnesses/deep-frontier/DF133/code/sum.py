import sys,math,statistics as st,collections
for p in sys.argv[1:]:
    mode=None; R=collections.defaultdict(list); tot=[]; seen=0; c=collections.defaultdict(list)
    for l in open(p):
        f=l.rstrip().split("\t")
        if f[1:2]==["key"]: seen+=1; mode={1:"4K",2:"1M",3:"whole"}[seen]; hd=f; continue
        if f[0] in("range","read") and f[1]!="total":
            v=dict(zip(hd,f)); k="mt" if "mt" in f[1] or f[1] in("py-loadfile","np-legacy-rand") else "seekable"
            R[mode,k].append((float(v["src_med"])/float(v["cdc_med"]),float(v["aa_med"])/float(v["cdc_med"])))
        elif f[1:2]==["total"]: tot.append((mode,f[2],f[3]))
        elif f[0]=="conc":
            kv=dict(x.split("=") for x in f if "=" in x); c[int(kv["size"]),int(kv["clients"]),f[4]].append((float(kv["req/s"]),float(kv["p99"])))
    print(p); g=lambda x: math.exp(st.mean(map(math.log,x)))
    for k,v in R.items(): print("  ",k,"n=%d src/cdc %.2f (max %.2f) aa/cdc %.2f"%(len(v),g([a for a,_ in v]),max(a for a,_ in v),g([b for _,b in v])))
    print("  ",tot); print("  ",{k:tuple(round(st.median(x),2) for x in zip(*v)) for k,v in sorted(c.items())})
