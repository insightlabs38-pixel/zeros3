from collections import defaultdict
from pathlib import Path
import re,statistics,sys
axis=sys.argv[1]
data=defaultdict(list)
for f in Path("raw").glob(axis+"-*.txt"):
 pattern=r"^kernel-(\w+)-([123])$" if axis=="kernel" else r"^native-(\w+)-(thin|wide)-([123])$"
 x=re.match(pattern,f.stem)
 if not x:continue
 mode=x.group(1)
 for ln in f.read_text().splitlines():
  m=re.match(r"BenchmarkLR34(\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",ln)
  if m:
   label,n,b,a=m.groups()
   if axis=="native":label=x.group(2)
   data[(label,mode)].append((float(n),int(b),int(a)))
print("case\tmode\tn\tmedian_ns\tmin_ns\tmax_ns\tB/op\tallocs/op")
for (case,mode),v in sorted(data.items()):
 ns,b,a=zip(*v)
 print(case,mode,len(v),statistics.median(ns),min(ns),max(ns),statistics.median(b),statistics.median(a),sep="\t")
