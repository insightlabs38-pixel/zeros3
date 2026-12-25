import sys,collections,statistics
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
 if 'upload1194 mode=' in l:
  r=dict(x.split('=',1)for x in l.split('upload1194 ',1)[1].split());d[r['mode']].append(r)
assert len(d['bytes'])==len(d['file'])==3
assert len({v['digest']for rs in d.values()for v in rs})==1
for mode in ('bytes','file'):
 print(mode,*[int(statistics.median(int(x[f])for x in d[mode]))for f in ('alloc','cpu_ns','wall_ns','prior_peak','peak')])
