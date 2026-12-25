import sys,collections,statistics
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 if 'walkcodec1189 file=' in l:
  r=dict(x.split('=',1)for x in l.split('walkcodec1189 ',1)[1].split());d[r['file'],int(r['rot'])][int(r['arm'])]=r
assert len(d)==20 and all(len(v)==3 for v in d.values())
for n in sorted({a for a,b in d}):
 z=[v for (a,b),v in d.items() if a==n];r=z[0][0]
 print(n,*[int(r[k])for k in ('count','all_abs','all_delta','all_comp','sparse_comp','last_comp','max_comp')],*[round(statistics.median(int(v[i]['encode_ns'])/max(1,int(v[0]['encode_ns'])) for v in z),3)for i in (1,2)])
