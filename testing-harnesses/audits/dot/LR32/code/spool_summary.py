import statistics,csv,sys
from pathlib import Path
out={}
for f in sorted(Path(sys.argv[1]).glob('*.log')):
 for line in f.read_text().splitlines():
  a=line.split()
  if a and a[0].startswith('BenchmarkLR32Spool'):
   r={a[i+1]:float(a[i]) for i in range(2,len(a)-1,2)}
   out.setdefault(a[0],[]).append(r)
metrics=['ns/op','B/op','allocs/op','arrayBound-B','ext4Peak-B','spool-RB/op','spool-WB/op']
w=csv.writer(sys.stdout);w.writerow(['benchmark','runs',*metrics])
for cfg,r in out.items():
 w.writerow([cfg,len(r),*[statistics.median(x[m] for x in r) for m in metrics]])
