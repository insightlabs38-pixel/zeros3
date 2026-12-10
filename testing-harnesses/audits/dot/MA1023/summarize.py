import collections,re,statistics as s,sys
d=collections.defaultdict(dict)
for x in open(sys.argv[1]):
 m=re.search(r'MA1023 cohort=(\S+) round=(\d+) arm=(\d+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+) records=(\d+) frames=(\d+)',x)
 if m:
  f,r,a,*n=m.groups();d[f][int(r),int(a)]=tuple(map(int,n))
for f,g in sorted(d.items()):
 print(f)
 assert len({v[-2:] for v in g.values()})==1
 for a in sorted({a for _,a in g}):
  r=range(4)
  print(a,'medians',*[s.median(g[i,a][j] for i in r) for j in range(6)],'paired',*[round(s.median(g[i,a][j]/g[i,0][j] for i in r),3) for j in range(4)])
