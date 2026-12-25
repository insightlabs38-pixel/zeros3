import sys,collections,statistics
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 if 'probe1184 family=' in l:
  r=dict(x.split('=',1) for x in l.split('probe1184 ',1)[1].split());d[r['family'],int(r['loc']),int(r['rot'])][int(r['arm'])]=r
assert len(d)==60 and all(len(v)==4 for v in d.values())
for family,loc in sorted(set((a,b) for a,b,c in d)):
 pairs=[v for (a,b,c),v in d.items() if (a,b)==(family,loc)]
 for arm in (1,2,3):
  ratios=[int(v[arm]['envelope'])/int(v[0]['envelope']) for v in pairs]
  assert len(set(ratios))==1,'deterministic pricing'
  timing=[int(v[arm]['cpu_ns'])/max(1,int(v[0]['cpu_ns'])) for v in pairs]
  print(family,loc,arm,'envelope',int(pairs[0][arm]['envelope']),'stock',int(pairs[0][0]['envelope']),'regret_pct',round(100*(ratios[0]-1),3),'match_cpu_ratio',round(statistics.median(timing),3),'wins',sum(x<1 for x in timing))
