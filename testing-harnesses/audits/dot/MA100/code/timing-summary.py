from pathlib import Path
from statistics import median
from collections import defaultdict
import re,sys
folder=Path(sys.argv[1]);d=defaultdict(list)
for f in folder.glob('*.txt'):
 for line in f.read_text().splitlines():
  m=re.match(r'^(BenchmarkLR58\S+)\s+\d+\s+(\d+(?:\.\d+)?) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',line)
  if m:d[m[1]].append(tuple(map(float,m.groups()[1:])))
print('case\tns\tB\tallocs\tn')
for k,v in sorted(d.items()):
 print(k,*[int(median(a)) for a in zip(*v)],len(v),sep='\t')
