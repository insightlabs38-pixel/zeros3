import collections,re,statistics as s,sys
d=collections.defaultdict(dict)
for fname in sys.argv[1:]:
 for line in open(fname):
  m=re.search(r'MA1017 fixture=(\S+) lane=(\S+) round=(\d+) arm=(\d+) B=(\d+) N=(\d+) wall=(\d+) builds=(\d+) work=(\d+)',line)
  if m:
   f,l,r,a,*nums=m.groups();d[f,l][int(r),int(a)]=tuple(map(int,nums))
for k,g in sorted(d.items()):
 assert len({v[-1] for v in g.values()})==1
 print(*k)
 for a in (0,1,2,4,7,8):
  rs=range(4)
  print(a,'paired',*[round(s.median(g[r,a][i]/g[r,0][i] for r in rs),3) for i in range(3)],'median',*[s.median(g[r,a][i] for r in rs) for i in range(5)])
