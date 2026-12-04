import json,sys,statistics as st,collections
# compare.py FILE BASEVARIANT NEWVARIANT : per-family medians over reps, aggregate ratios
rows=[json.loads(l) for l in open(sys.argv[1])]
A,B=sys.argv[2],sys.argv[3]
g=collections.defaultdict(list)
for r in rows: g[(r['family'],r['variant'])].append(r)
def get(r,k):
    if k.startswith('remote.'):
        x=r['remote']
        for p in k.split('.')[1:]: x=x[p]
        return x
    if k=='cold': return r['cold']['bytes']
    return r[k]
keys=['cold','alloc','rebalance_cpu','rebalance_wall','read_cpu','read_wall','range4k_us','rss_peak',
      'remote.local_alloc','remote.remote_bytes','remote.sparse4k.bytes','remote.sparse4k.gets','remote.sparse4k.ms_per_read','remote.whole.bytes','remote.whole.wall']
fams=sorted({f for f,_ in g}, key=lambda f:[r['family'] for r in rows].index(f))
tot={A:collections.Counter(),B:collections.Counter()}
print('family'.ljust(12),' '.join(k.replace('remote.','r.')[:14].rjust(14) for k in keys))
for f in fams:
    if (f,A) not in g or (f,B) not in g: continue
    cells=[]
    for k in keys:
        a=st.median(get(r,k) for r in g[(f,A)]); b=st.median(get(r,k) for r in g[(f,B)])
        tot[A][k]+=a; tot[B][k]+=b
        cells.append((f"{(b/a-1)*100:+.1f}%" if a else ('=' if b==0 else 'new')).rjust(14))
    print(f.ljust(12),' '.join(cells))
print('AGG ratio'.ljust(12),' '.join((f"{tot[B][k]/tot[A][k]:.3f}" if tot[A][k] else '-').rjust(14) for k in keys))
print('AGG '+A, {k:round(v,2) for k,v in tot[A].items()})
print('AGG '+B, {k:round(v,2) for k,v in tot[B].items()})
print('reps', {k:len(v) for k,v in g.items()}.__len__(), 'n per', set(len(v) for v in g.values()))
