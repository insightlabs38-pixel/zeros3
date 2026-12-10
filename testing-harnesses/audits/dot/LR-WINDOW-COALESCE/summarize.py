import re,statistics as s,sys,collections
d=collections.defaultdict(dict)
for x in open(sys.argv[1]):
 m=re.search(r'LRWIN fixture=(\S+) round=(\d+) arm=(\d+) cache=(\d+) clients=(\d+) spread=(\S+) B=(\d+) p50=(\d+) p95=(\d+) fills=(\d+) joins=(\d+) hits=(\d+) decode=(\d+) resident=(\d+)',x)
 if m:
  f,r,a,b,n,p,*v=m.groups();d[f,int(b),int(n),p][int(r),int(a)]=tuple(map(int,v))
for key,g in sorted(d.items()):
 print(*key)
 for a in [0,4,8]:
  r=range(5)
  print(' arm',a,'median B/p50/p95/fills/joins/hits/decode/resident=',*[s.median(g[i,a][j] for i in r) for j in range(8)],'paired B/p50/p95=',*[round(s.median(g[i,a][j]/g[i,0][j] for i in r),3) for j in range(3)])
