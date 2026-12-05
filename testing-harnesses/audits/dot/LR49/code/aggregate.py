#!/usr/bin/env python3
from pathlib import Path
from collections import defaultdict
import sys,re,statistics
for file in sys.argv[1:]:
 groups=defaultdict(list)
 lane=""
 for l in Path(file).read_text().splitlines():
  if l.startswith("lane="):
   lane=l[5:].strip()
  m=re.match(r'Benchmark(\S+)-2\s+\d+\s+(\d+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',l)
  if m: groups[(m[1],lane)].append(tuple(map(int,m.groups()[1:])))
 for (k,l),x in sorted(groups.items()):
  print(k,l,len(x),*(statistics.median(t) for t in zip(*x)))
