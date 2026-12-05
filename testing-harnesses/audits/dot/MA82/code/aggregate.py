#!/usr/bin/env python3
from pathlib import Path
from collections import defaultdict
import re,statistics,sys
for path in sys.argv[1:]:
 lane=""
 d=defaultdict(list)
 for x in Path(path).read_text().splitlines():
  if x.startswith('lane='): lane=x[5:].strip()
  m=re.match(r'Benchmark(\S+)-2\s+\d+\s+(\d+) ns/op\s+(?:[\d.]+ MB/s\s+)?(\d+) B/op\s+(\d+) allocs/op',x)
  if m:d[(m[1],lane)].append(tuple(map(int,m.groups()[1:])))
 print(path)
 for (k,l),v in sorted(d.items()):print(k,l,len(v),*(int(statistics.median(z)) for z in zip(*v)))
