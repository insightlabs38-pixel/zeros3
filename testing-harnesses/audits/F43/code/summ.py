import sys,re,statistics as st,collections as C
rows=[l.rstrip('\n').split('\t') for l in open(sys.argv[1]) if l.startswith('F43ROW')]
def kv(r): return {a.split('=',1)[0]:a.split('=',1)[1] for a in r if '=' in a}
empty=[int(kv(r)['alloc_final']) for r in rows if r[1]=='empty'][0]
print('empty floor',empty)
B=C.OrderedDict(); R=C.defaultdict(lambda:C.defaultdict(list))
for r in rows:
    if r[1]=='build': B.setdefault(r[2],{})[r[5]]=kv(r)|{'prov':r[3]}
    if r[1]=='read': d=kv(r); R[r[2]][r[3]].append((float(d['whole_all_ms']),float(d['r4k_mean_us']),float(d['MBps'])))
for w,arms in B.items():
    cdc=int(arms['cdc']['alloc_final'])-empty; b=int(arms['cdc']['bytes'])
    line=f"{w:22s} {arms['cdc']['prov'][:9]:9s} v={arms['cdc']['versions']} bytes={b/1e6:6.2f}M "
    for a,d in arms.items():
        al=int(d['alloc_final'])-empty
        rd=R[w].get(a,[]); wm=st.median(x[0] for x in rd) if rd else 0; r4=st.median(x[1] for x in rd) if rd else 0
        line+=f"| {a} {al/1e3:8.0f}K {wm:6.1f}ms {r4:5.0f}us cpu{float(d['step_cpu_ms']):6.0f} "+(f"ng{d.get('nogain','')}" if 'nogain' in d else '')
    print(line)
