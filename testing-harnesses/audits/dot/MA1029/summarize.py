import collections,re,statistics as s,sys
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 m=re.search(r'MA1029 fixture=(\S+) fresh=(\S+) n=(\d+) arm=(\d+) round=(\d+) B=(\d+) N=(\d+) wall=(\d+) children=(\d+) pack_calls=(\d+) pack_bytes=(\d+)',l)
 if m:
  f,c,n,a,r,b,z,w,ch,p,k=m.groups();d[f,c,int(n)][int(r),int(a)]=tuple(map(int,[b,z,w,p,k]))
for k,g in sorted(d.items()):
 print(*k)
 for a in (0,1,2,4,7,8):
  print(a,'ratio',*[round(s.median(g[i,a][j]/g[i,0][j] for i in range(3)),3) if all(g[i,0][j] for i in range(3))else None for j in range(5)],'medians',*[s.median(g[i,a][j] for i in range(3))for j in range(5)])
