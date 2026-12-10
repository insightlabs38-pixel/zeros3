import re,statistics as s,sys,collections
g=collections.defaultdict(dict)
for x in open(sys.argv[1]):
 m=re.search(r'mixed budget=(\d+) round=(\d+) arm=(\d+) parse=(\d+) entries=(\d+) exe=(\d+) flat=(\d+) charge=(\d+) B=(\d+) heap=(-?\d+) wall=(\d+)',x)
 if m:
  k,r,a,*nums=map(int,m.groups())
  g['mixed',k][r,a]=list(nums)
 m=re.search(r'wide file=(\S+) round=(\d+) arm=(\d+) n0=(\d+) n1=(\d+) n2=(\d+) n3=(\d+)',x)
 if m:
  k,r,a,*nums=m.groups()
  ns=list(map(int,nums));g['wide',k][int(r),int(a)]=[s.median(ns),max(ns)]
for k,read in g.items():
 print(*k)
 for a in sorted({a for _,a in read}):
  rs=range(5)
  m=[s.median(read[r,a][i] for r in rs) for i in range(len(read[0,a]))]
  print(a,'medians',m,'paired ratios',[round(s.median(read[r,a][i]/read[r,0][i] for r in rs),3) for i in range(len(m)) if all(read[r,0][i]!=0 for r in rs)])
