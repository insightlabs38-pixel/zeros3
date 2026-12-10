import re,sys,statistics as s,collections
d=collections.defaultdict(dict)
for line in open(sys.argv[1]):
 m=re.search(r'MA1027 fixture=(\S+) fresh=(\S+) n=(\d+) arm=(\d+) round=(\d+) B=(\d+) N=(\d+) wall=(\d+) children=(\d+)',line)
 if m:
  f,fr,n,a,r,*v=m.groups();d[f,fr,int(n)][int(r),int(a)]=tuple(map(int,v))
for t,k in sorted(d.items()):
 print(*t)
 for a in [0,1,2,4,7,8]:
  r=range(4)
  print(a, 'ratio',*[round(s.median(k[i,a][j]/k[i,0][j] for i in r),3) for j in range(3)],'median',*[s.median(k[i,a][j] for i in r) for j in range(3)])
