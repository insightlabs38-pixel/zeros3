import re,statistics as s,sys,collections
d=collections.defaultdict(dict)
for x in open(sys.argv[1]):
 m=re.search(r'MA1024 fixture=(\S+) fresh=(\S+) size=(\d+) round=(\d+) arm=(\d+) B=(\d+) N=(\d+) wall=(\d+) built=(\d+) sourced=(\d+)',x)
 if m:
  f,fr,n,r,a,*values=m.groups();d[f,fr,n][int(r),int(a)]=tuple(map(int,values))
for k,g in sorted(d.items()):
 print(*k)
 assert len({v[-1] for v in g.values()})==1
 for a in (0,1,2,8):
  r=range(4)
  print(a,'paired',*[round(s.median(g[i,a][j]/g[i,0][j] for i in r),3) for j in range(3)],'medians',*[s.median(g[i,a][j] for i in r) for j in range(5)])
