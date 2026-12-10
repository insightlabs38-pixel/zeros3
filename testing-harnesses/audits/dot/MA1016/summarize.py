import collections,re,statistics as s,sys
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 m=re.search(r'MA1016 corpus=(\S+) round=(\d+) arm=(\d+) stride=(\d+) cpu=(\d+) wall=(\d+) B=(\d+) index=(\d+) own=(\d+) wire=(\d+) copied=(\d+) record=(\w+)',l)
 if m:
  f,r,a,stride,*nums,h=m.groups()
  d[f][int(r),int(a)]=tuple(map(int,nums))+(int(stride),h)
for f,g in sorted(d.items()):
 print(f)
 for arm in range(5):
  r=range(4)
  print(arm,'medians',*[s.median(g[x,arm][i] for x in r) for i in range(8)],'paired',*[round(s.median(g[x,arm][i]/g[x,0][i] for x in r),4) for i in range(7)])
