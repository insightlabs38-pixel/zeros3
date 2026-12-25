import collections,statistics,sys
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 if 'codec1188 rows=' not in l:continue
 r=dict(x.split('=',1)for x in l.split('codec1188 ',1)[1].split());d[int(r['rows']),int(r['changed']),int(r['width']),int(r['rot'])][int(r['arm'])]=r
assert len(d)==160 and all(len(v)==2 for v in d.values())
for a,b,c in sorted({k[:3] for k in d}):
 z=[v for k,v in d.items() if k[:3]==(a,b,c)]
 assert len(z)==5
 r=z[0][0];f=int(r['raw']);bm=int(r['bitmap']);gz=int(r['gzip'])
 print(a,b,c,f,bm,gz,round(bm/f,3),round(gz/f,3),round(statistics.median(int(v[1]['cpu_ns'])/max(1,int(v[0]['cpu_ns'])) for v in z),3),int(r['native_bodies']))
