import collections,re,statistics as s,sys
g=collections.defaultdict(dict)
for x in open(sys.argv[1]):
 m=re.search(r'MA1005 native=(\S+) lane=(\S+) round=(\d+) arm=(\d+) B=(\d+) N=(\d+) wall=(\d+) loads=(\d+) bytes=(\d+)',x)
 if m:
  f,l,r,a,*nums=m.groups();g[f,l][int(r),int(a)]=tuple(map(int,nums))
for k,d in sorted(g.items()):
 print(*k)
 for a in sorted({a for _,a in d}):
  r=range(5)
  assert len({d[i,a][3:] for i in r})==1
  print(a, 'paired',*[round(s.median(d[i,a][j]/d[i,0][j] for i in r),3) for j in range(3)],'medians',*[s.median(d[i,a][j] for i in r) for j in range(5)])
