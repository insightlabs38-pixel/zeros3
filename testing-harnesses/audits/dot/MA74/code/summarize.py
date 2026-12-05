#!/usr/bin/env python3
"""Report the median and min/max of each interleaved benchmark cell."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys
where=Path(sys.argv[1]) if len(sys.argv)>1 else Path("raw")
print("ablation\tbenchmark\tvariant\tunit\tmedian\tmin\tmax\tn")
for f in sorted(where.glob("*-ab.txt")):
 v="?"
 fields=defaultdict(list)
 for row in f.read_text().splitlines():
  if row.startswith("variant="):
   v=row.split()[0][8:]
  elif row.startswith("Benchmark"):
   cols=row.split()
   name=re.sub(r"-\d+$","",cols[0])
   for val,unit in zip(cols[2::2],cols[3::2]):
    if unit!="MB/s":
     fields[name,v,unit].append(float(val))
 for (name,v,unit),rs in fields.items():
  print(f"{f.stem}\t{name}\t{v}\t{unit}\t{median(rs):.9g}\t{min(rs):.9g}\t{max(rs):.9g}\t{len(rs)}")
