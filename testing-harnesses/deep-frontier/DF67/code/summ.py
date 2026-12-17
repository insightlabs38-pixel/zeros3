import sys,re,statistics as st,collections
d=collections.defaultdict(lambda: collections.defaultdict(list))
for l in open(sys.argv[1]):
    b,r,rest=l.rstrip('\n').split('\t',2)
    kv=dict(x.split('=',1) for x in rest.split()[1:])
    lane=(kv['size'],kv['mode'],kv['c'])
    for k in ('wall-us/op','cpu-us/op','B/op','allocs/op','p50-us','p99-us','segsync/op'):
        d[lane][(b,k)].append(float(kv[k]))
bins=sorted({b for lane in d for (b,k) in d[lane]})
base=sys.argv[2] if len(sys.argv)>2 else bins[0]
for lane in d:
    out=[]
    for k in ('wall-us/op','cpu-us/op','p99-us','B/op','allocs/op'):
        bm=st.median(d[lane][(base,k)])
        s=f"{k.split('/')[0]}={bm:.0f}"
        for b in bins:
            if b==base: continue
            s+=f" {b}:{st.median(d[lane][(b,k)])/bm:.3f}"
        out.append(s)
    print(' '.join(lane),'|',' | '.join(out))
