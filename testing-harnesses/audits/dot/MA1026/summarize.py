import sys,statistics as s,re,collections
d=collections.defaultdict(dict)
for x in open(sys.argv[1]):
 m=re.search(r'MA1026 storage=(\S+) round=(\d+) arm=(\d+) translated=(\d+) frames=(\d+) total=(\d+) packs=(\d+) id=(\w+)',x)
 if m:
  f,r,a,*y,h=m.groups();d[f,'storage'][int(r),int(a)]=tuple(map(int,y))
 m=re.search(r'MA1026 signed=(\S+) round=(\d+) arm=(\d+) size=(\d+) p95_calls=(\d+) p95_pack_bytes=(\d+) p95_time=(\d+)',x)
 if m:
  f,r,a,k,*y=m.groups();d[f,k][int(r),int(a)]=tuple(map(int,y))
for k,g in sorted(d.items()):
 print(*k)
 for a in range(5):
  r=range(3)
  print(a,'medians',*[s.median(g[i,a][j] for i in r) for j in range(len(g[0,a]))],'ratio',*[round(s.median(g[i,a][j]/g[i,0][j] for i in r),3) for j in range(len(g[0,a]))])
