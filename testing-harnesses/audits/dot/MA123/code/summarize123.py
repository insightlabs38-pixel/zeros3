from pathlib import Path
import re,sys,statistics,collections
d=Path(sys.argv[1]);t=collections.defaultdict(list);w=collections.defaultdict(list)
prefix=sys.argv[2] if len(sys.argv)>2 else ''
for f in d.glob(prefix+'quiet-*-*-*.log'):
 _,axis,trial,mode=f.stem.removeprefix(prefix).split('-',3)
 for l in f.read_text().splitlines():
  if axis=='pack':
   a=l.split('\t')
   if a[0]=='WINDOW123': w[mode,a[1]].append(tuple(map(int,a[3:])))
  else:
   m=re.search(r'(BenchmarkMA123\S+)[ \t]+\d+[ \t]+([\d.]+) ns/op[ \t]+(\d+) B/op[ \t]+(\d+) allocs/op',l)
   if m:t[mode,m[1]].append(tuple(map(float,m.groups()[1:])))
print("mode\tpack\tcells\tmedian_reads\tmedian_bytes\tmedian_hits")
for (m,k),v in sorted(w.items()):print(m,k,len(v),*map(statistics.median,zip(*v)),sep='\t')
print("mode\tbench\tcells\tmedian_ns\tmedian_B\tmedian_allocs")
for (m,k),v in sorted(t.items()):print(m,k,len(v),*map(statistics.median,zip(*v)),sep='\t')
