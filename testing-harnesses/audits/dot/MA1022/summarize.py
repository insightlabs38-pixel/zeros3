import collections,re,statistics as s,sys
d=collections.defaultdict(dict)
for x in open(sys.argv[1]):
 m=re.search(r'MA1022 fixture=(\S+) round=(\d+) arm=(\d+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+) keys=(\d+) placed=(\d+) work=(\d+)',x)
 if m:
  f,r,a,*n=m.groups();d[f][int(r),int(a)]=tuple(map(int,n))
for f,g in sorted(d.items()):
 print(f)
 assert len({v[-2:] for v in g.values()})==1
 for arm in sorted({a for _,a in g}):
  r=range(4)
  print(arm,'medians',*[s.median(g[x,arm][i] for x in r) for i in range(7)],'paired',*[round(s.median(g[x,arm][i]/g[x,0][i] for x in r),3) for i in range(5)])
