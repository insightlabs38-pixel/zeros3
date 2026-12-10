import re,statistics as s,sys,collections
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 m=re.search(r'fixture=(\S+) arm=(\d+) round=(\d+).* cpu=(\d+) wall=(\d+) B=(\d+) N=(\d+)',l)
 if m:
  f,a,r,*nums=m.groups();d[f][int(r),int(a)]=list(map(int,nums))
for f,g in d.items():
 for arm in [0,1,2,4,7,8]:
  print(f,'arm',arm, 'paired CPU wall bytes allocs:',*(f'{s.median(g[r,arm][i]/g[r,0][i] for r in range(5)):.3f}'for i in range(4)), 'median values:',*(s.median(g[r,arm][i] for r in range(5))for i in range(4)))
  print('  cpu pairs:',*[f'{g[r,arm][0]/g[r,0][0]:.3f}'for r in range(5)])
