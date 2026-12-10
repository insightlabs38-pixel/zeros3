import sys,collections,statistics as st
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
    p=l.split()
    b,kind=p[0],p[2]
    kv=dict(x.split('=',1) for x in p[3:])
    for k in ('open-ms','scan-ms','seal-ms','cpu-ms'):
        if k in kv: d[(kind,kv['objects'],k,b)].append(float(kv[k]))
keys=sorted({(a,o,k) for (a,o,k,b) in d})
for a,o,k in keys:
    base=st.median(d[(a,o,k,'basef')])
    s=f"{a} objects={o} {k}: basef={base:.1f}"
    for b in ('basef2','final'):
        if (a,o,k,b) in d: s+=f" {b}={st.median(d[(a,o,k,b)]):.1f} ({st.median(d[(a,o,k,b)])/base:.3f})"
    print(s)
