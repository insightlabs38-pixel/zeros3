import statistics as s,re,collections,sys
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 a=re.search(r'MA1012 fixture=(\S+) lane=(\S+) fresh=(\S+) round=(\d+) arm=(\d+) B=(\d+) N=(\d+) wall=(\d+) parses=(\d+) sourced=(\d+)',l)
 if a:
  f,w,c,r,b,*n=a.groups();d[f,w,c][int(r),int(b)]=tuple(map(int,n))
for k,g in sorted(d.items()):
 print(*k)
 assert len({v[-1] for v in g.values()})==1
 for a in [0,1,2,3,8]:
  rs=range(4)
  print('  ',a,'paired',*[round(s.median(g[r,a][j]/g[r,0][j] for r in rs),3) for j in range(3)],'median',*[s.median(g[r,a][j] for r in rs) for j in range(5)])
