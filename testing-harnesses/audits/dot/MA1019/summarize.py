import re,statistics as s,sys,collections
d=collections.defaultdict(dict)
for x in open(sys.argv[1]):
 m=re.search(r'MA10(?:19|21) fixture=(\S+) round=(\d+) arm=(\d+) cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+) keys=(\d+) frames=(\d+) records=(\d+) profile_us=([0-9.]+) rep=(\w+)',x)
 if m:
  f,r,a,*v,profile,h=m.groups();d[f][int(r),int(a)]=tuple(map(int,v))+(float(profile),h)
for f,g in sorted(d.items()):
 print(f)
 assert len({v[-4:] for v in g.values()})==1
 for a in sorted({a for _,a in g}):
  r=range(4)
  print(a,'medians',*[s.median(g[i,a][j] for i in r) for j in range(8)],'paired',*[round(s.median(g[i,a][j]/g[i,0][j] for i in r),3) for j in range(4)])
