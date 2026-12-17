#!/usr/bin/env python3
# sum.py DIR : per workload/arm medians of offline repack/gc/compact cost, plus checks.
import glob, re, statistics as st, sys, collections
d=sys.argv[1]
R=collections.defaultdict(lambda: collections.defaultdict(list))
B=collections.defaultdict(dict)
for f in sorted(glob.glob(d+'/*-r*-*.txt')):
    wl,r,arm=re.match(r'.*/(\w+)-r(\d+)-(\w+)\.txt',f).groups()
    txt=open(f).read()
    ok='verify_deep=ok' in txt and 'rc=0' in txt
    tot=collections.Counter(); bw=[]
    for m in re.finditer(r'DF122OFF\t(\d+)-(o\w+)\tcpu_ms=(\d+)\twall_ms=(\d+)\talloc_mb=([\d.]+)(.*)',txt):
        step=m.group(2)
        tot[step+'_cpu']+=int(m.group(3)); tot[step+'_wall']+=int(m.group(4)); tot[step+'_alloc']+=float(m.group(5))
        x=re.search(r' bw=(\d+)',m.group(6))
        if x: bw.append(int(x.group(1)))
        x=re.search(r' recs=(\d+)',m.group(6))
        if x: tot['recs']+=int(x.group(1))
    for k,v in tot.items(): R[(wl,arm)][k].append(v)
    R[(wl,arm)]['ok'].append(ok)
    B[(wl,arm)][r]=bw
wls=sorted({k[0] for k in R})
for wl in wls:
    print(f'== {wl}')
    for arm in ['A','A2','B','B0']:
        v=R.get((wl,arm))
        if not v: continue
        def md(k): return st.median(v[k]) if v[k] else 0
        def sp(k): return (min(v[k]),max(v[k])) if v[k] else (0,0)
        print(f"{arm:3} n={len(v['ok'])} ok={all(v['ok'])} repack_cpu={md('orepack_cpu'):.0f} {sp('orepack_cpu')} repack_wall={md('orepack_wall'):.0f} {sp('orepack_wall')} gc_cpu={md('ogc_cpu'):.0f} compact_cpu={md('ocompact_cpu'):.0f} repack_alloc={md('orepack_alloc'):.0f} recs={md('recs'):.0f}")
    a=R[(wl,'A')]['orepack_cpu']; b=R[(wl,'B')]['orepack_cpu']; a2=R[(wl,'A2')]['orepack_cpu']; b0=R[(wl,'B0')]['orepack_cpu']
    if a and b and a2 and b0:
        print(f"   B/A cpu {st.median(b)/st.median(a):.3f}  A2/A {st.median(a2)/st.median(a):.3f}  B0/A {st.median(b0)/st.median(a):.3f}")
        aw=R[(wl,'A')]['orepack_wall']; bw_=R[(wl,'B')]['orepack_wall']
        print(f"   B/A wall {st.median(bw_)/st.median(aw):.3f}")
    same=all(B[(wl,'A')].get(r)==B[(wl,x)].get(r) for x in ['A2','B','B0'] for r in B[(wl,'A')])
    print('   bytes written identical across arms per round:', same)
