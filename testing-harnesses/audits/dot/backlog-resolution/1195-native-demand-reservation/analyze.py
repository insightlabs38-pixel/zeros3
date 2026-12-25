import sys,collections,statistics
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 if 'slots1195 family=' in l:
  r=dict(x.split('=',1)for x in l.split('slots1195 ',1)[1].split());d[r['family'],int(r['rot'])][int(r['reserved'])]=r
assert len(d)==6 and all(len(v)==2 for v in d.values())
for f in sorted({a for a,b in d}):
 z=[v for (a,b),v in d.items()if a==f]
 print(f)
 for k in ('overlap','p95_ns','p99_ns','sojourn95_ns','bulk_ns','bulk_bytes','gets','origin_bytes'):
  print(k,*[int(statistics.median(int(v[i][k])for v in z))for i in (0,2)],'paired_ratio',round(statistics.median(int(v[2][k])/max(1,int(v[0][k]))for v in z),3))
