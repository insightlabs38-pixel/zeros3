import collections,re,statistics,sys
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 if ' trace=' in l: print(l.split('MA995 ')[1].strip())
 for pattern,table in [(r'build=(\S+) round=(\d+) arm=(\d+) ns=(\d+) B=(\d+)','build'),(r'lookup=(\S+) lane=(\d+) round=(\d+) arm=(\d+) ns=(\d+) exact=([a-f0-9]+)','lookup')]:
  m=re.search(pattern,l)
  if not m:continue
  if table=='build':
   f,r,a,n,b=m.groups();d[f,table][int(r),int(a)]=(int(n),int(b))
  else:
   f,lane,r,a,n,h=m.groups();d[f,table+lane][int(r),int(a)]=(int(n),h)
for (f,l),g in sorted(d.items()):
 m=statistics.median
 if l.startswith('lookup'):assert len({h for n,h in g.values()})==1
 print(f,l,end=' ')
 for a in range(3):
  left=m(g[r,a][0]/g[r,0][0] for r in range(8))
  center=m(g[r,a][0] for r in range(8))
  suffix=f' B={m(g[r,a][1] for r in range(8)):.0f} B_rel={m(g[r,a][1]/g[r,0][1] for r in range(8)):.3f}' if l=='build' else ''
  print(f'| arm={a} ns={center:.0f} ratio={left:.3f}'+suffix,end=' ')
 print()
