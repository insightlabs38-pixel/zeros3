import re,sys,statistics as s,collections
d=collections.defaultdict(dict)
for x in open(sys.argv[1]):
 g=re.search(r'ghost=(\S+) round=(\d+) arm=(\d+) B=(\d+) wall=(\d+) bypass=(\d+)',x)
 if g:
  f,r,a,b,t,v=g.groups();d['ghost',f][int(r),int(a)]=(int(b),int(t),int(v))
 g=re.search(r'signed=(\S+) budget=(\d+) lane=(\d+) round=(\d+) arm=(\d+) B=(\d+) wall=(\d+) hits=(\d+) misses=(\d+) joins=(\d+) bypass=(\d+) dec=(\d+) resident=(\d+)',x)
 if g:
  f,b,l,r,a,*v=g.groups();d['signed',f,b,l][int(r),int(a)]=tuple(map(int,v))
for k,g in d.items():
 print(*k)
 for a in sorted({a for _,a in g}):
  rs=[r for r,b in g if b==a and (r,0) in g]
  med=[s.median(g[r,a][j] for r in rs) for j in range(len(g[rs[0],a]))]
  rel=[s.median(g[r,a][j]/g[r,0][j] for r in rs) for j in range(2)]
  print(f' arm={a} B/wall={rel[0]:.3f}/{rel[1]:.3f} med=',*med)
