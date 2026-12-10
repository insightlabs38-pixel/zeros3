import collections, re, sys, statistics as s
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 m=re.search(r'fixture=(\S+) lane=(\S+) fresh=(\S+) round=(\d+) arm=(\d+) B=(\d+) N=(\d+) wall=(\d+) max=(\d+)',l)
 if not m:continue
 a,b,c,r,t,x,n,w,p=m.groups()
 d[a,b,c][int(r),int(t)]=(int(x),int(n),int(w),int(p))
for (a,b,c), g in d.items():
 print(f'{a} {b} {c:5}',end=' ')
 for arm in (1,2,4,7):
  ratios=[s.median(g[r,arm][i]/g[r,0][i] for r in range(4)) for i in range(4)]
  print(f"{arm}:"+"/".join(f"{z:.3f}" for z in ratios),end=' ')
 print()
