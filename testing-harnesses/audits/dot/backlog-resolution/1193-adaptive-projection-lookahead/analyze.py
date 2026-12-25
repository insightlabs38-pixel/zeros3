import collections,statistics,sys
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 if 'adapt1193 rows=' in l:
  r=dict(x.split('=',1)for x in l.split('adapt1193 ',1)[1].split());d[int(r['rows']),int(r['delay_ms']),int(r['rot'])][int(r['arm'])]=r
assert len(d)==18 and all(len(v)==2 for v in d.values())
for k in sorted({x[:2]for x in d}):
 z=[v for a,v in d.items() if a[:2]==k]
 print(*k,'rounds',[(v[0]['rounds'],v[1]['rounds'])for v in z],'bytes median',[int(statistics.median(int(v[i]['req'])+int(v[i]['resp'])for v in z))for i in (0,1)],'wall median ms',[round(statistics.median(int(v[i]['wall_ns'])for v in z)/1e6,3)for i in (0,1)],'paired ratio',round(statistics.median(int(v[1]['wall_ns'])/int(v[0]['wall_ns'])for v in z),3))
