import re,collections,statistics,sys
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
    f=l.split()
    b=f[0]; name=f[2].rsplit('-',1)[0].replace('BenchmarkDF57Engine/','')
    ns=float(f[f.index('ns/op')-1])
    al=f[f.index('allocs/op')-1] if 'allocs/op' in f else '-'
    by=f[f.index('B/op')-1] if 'B/op' in f else '-'
    d[(name,b)].append((ns,by,al))
bs=sorted(set(k[1] for k in d))
for name in sorted(set(k[0] for k in d)):
    m=lambda b: statistics.median(x[0] for x in d[(name,b)])
    row=" | ".join(f"{b} {m(b):>10.0f}ns {d[(name,b)][0][1]:>8}B {d[(name,b)][0][2]:>5}al" for b in bs)
    print(f"{name:12s} | {row} | cand/base {m('cand')/m('base'):.3f} A/A {m('base2')/m('base'):.3f}")
