#!/usr/bin/env python3
import statistics,re,sys
from collections import defaultdict
from pathlib import Path
for name in sys.argv[1:]:
 d=defaultdict(list);lane=''
 for l in Path(name).read_text().splitlines():
  if l.startswith('lane='):lane=l[5:].strip()
  m=re.match(r'Benchmark(MA81\w+/\S+)-2\s+\d+\s+(\d+) ns/op\s+(?:[\d.]+ MB/s\s+)?(\d+) B/op\s+(\d+) allocs/op',l)
  if m:d[(m[1],lane)].append(tuple(map(int,m.groups()[1:])))
 print(name)
 for (k,l),v in sorted(d.items()): print(k,l,len(v),*(int(statistics.median(x)) for x in zip(*v)))
