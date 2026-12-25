import sys,collections,statistics
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 if 'prefix1185 family=' in l:
  r=dict(x.split('=',1) for x in l.split('prefix1185 ',1)[1].split());d[r['family'],int(r['rot'])][int(r['reopen'])]=r
assert len(d)==6 and all(len(v)==2 for v in d.values())
for fam in sorted({a for a,b in d}):
 z=[v for (a,b),v in d.items() if a==fam]
 print(fam,'resident then reopen',*[tuple(int(statistics.median(int(v[i][f]) for v in z)) for i in (0,1)) for f in ('refs','payload_reads','cpu_ns','wall_ns','sha_state','walk_places','walk_carry')])
 assert all(v[0]['sha']==v[1]['sha'] for v in z)
