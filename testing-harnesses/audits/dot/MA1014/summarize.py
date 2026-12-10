import re, sys, statistics as s, collections
d=collections.defaultdict(dict)
for x in open(sys.argv[1]):
 m=re.search(r'(?:MA1008|MA1009|MA1014) native=(\S+) round=(\d+) arm=(\d+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+)(?: index=(\d+))? copied=(\d+) record=(\w+)',x)
 if m:
  f,r,a,c,w,b,n,i,k,h=m.groups();d['prepare',f][int(r),int(a)]=(int(c),int(w),int(b),int(n),int(i or 0),int(k),h)
 m=re.search(r'MA1009 retained=(\S+) round=(\d+) arm=(\d+) entries=(\d+) heap=(-?\d+)',x)
 if m:
  f,r,a,n,h=m.groups();d['heap',f][int(r),int(a)]=(int(n),int(h))
for (mode,f),g in sorted(d.items()):
 print(mode,f)
 if mode=='prepare':assert len({v[-1] for v in g.values()})==1
 for a in sorted({a for _,a in g}):
  r=sorted(x for x,b in g if b==a and (x,0) in g)
  m=len(g[r[0],a])-(mode=='prepare')
  values=[s.median(g[x,a][i] for x in r) for i in range(m)]
  ratios=[s.median(g[x,a][i]/g[x,0][i] for x in r) for i in range(3 if mode=='prepare' else 2)]
  print(' arm',a,'median',values,'paired',[round(v,3) for v in ratios])
