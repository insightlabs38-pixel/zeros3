"""Reduce three separate exact-fallback test processes without pooling samples across lanes."""
import collections as C, pathlib, re, statistics as S, sys
p=pathlib.Path(sys.argv[1])
g=C.defaultdict(list)
for f in p.glob('*.txt'):
 for l in f.read_text().splitlines():
  m=re.match(r'^(BenchmarkLR57Correction/.+)/([^ /\t]+)\s+\d+\s+(\d+(?:\.\d+)?) ns/op\s+\S+ MB/s\s+(\d+) B/op\s+(\d+) allocs/op',l)
  if m:
   k,lane,*a=m.groups(); lane={'fixup-false':'row','fixup-true':'correction'}.get(lane,lane)
   g[k,lane].append(tuple(map(float,a)))
print('case\tlane\tns\tratio\tB\tallocs\tn')
for (k,lane),a in sorted(g.items()):
 x=[S.median(z) for z in zip(*a)]
 base=S.median(z[0] for z in g[k,'row'])
 print(k,lane,int(x[0]),round(x[0]/base,4),int(x[1]),int(x[2]),len(a),sep='\t')
