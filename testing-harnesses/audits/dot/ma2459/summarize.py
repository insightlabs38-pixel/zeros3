import collections,re,statistics,sys
rows=collections.defaultdict(list)
for line in open(sys.argv[1]):
 if 'MA2459 row' not in line: continue
 a=dict(re.findall(r'(\w+)=([\w]+)',line))
 phase=list(map(int,re.findall(r'\d+',line.split('phases=')[1])))
 assert len(phase)==15
 rows[a['lane'],int(a['cap'])>>20,int(a['mode'])].append([int(a[k]) for k in ('gets','bytes','evictions','ns')]+phase)
assert len(rows)==18
for key,v in sorted(rows.items()):
 assert len(v)==4
 med=[statistics.median(c) for c in zip(*v)]
 print(*key,'gets/bytes/evictions/ms',*med[:3],round(med[3]/1e6,3),'phase GET deltas',*[sorted({r[4+j*3]-(r[1+j*3] if j else 0) for r in v}) for j in range(5)])
