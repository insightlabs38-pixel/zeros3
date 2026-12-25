import collections,statistics,sys
for mark in ('sparse1191','warm1191','retain1191'):
 d=collections.defaultdict(dict)
 for l in open(sys.argv[1]):
  if mark+' rows=' in l:
   r=dict(x.split('=',1)for x in l.split(mark+' ',1)[1].split());d[int(r['rows']),int(r['rot'])][int(r['arm'])]=r
 print(mark)
 for n in sorted({a for a,b in d}):
  z=[v for (a,b),v in d.items()if a==n]
  if mark=='retain1191':print(n,'retained per tree',*[int(statistics.median(int(v[i]['per_tree'])for v in z))for i in (0,1)])
  else:print(n,'alloc',*[int(statistics.median(int(v[i]['alloc'])for v in z))for i in (0,1)],'CPU/wall'+('/branch'if mark=='warm1191'else''),*[round(statistics.median(int(v[1][f])/max(1,int(v[0][f]))for v in z),3)for f in (('cpu_ns','wall_ns','branch_cpu_ns')if mark=='warm1191'else('cpu_ns','wall_ns'))],z[0][1]['sparse'])
