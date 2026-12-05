#!/usr/bin/env python3
import re, sys, statistics
from pathlib import Path
for f in sys.argv[1:]:
 buckets={}
 for line in Path(f).read_text().splitlines():
  m=re.match(r'(Benchmark\S+)-2\s+\d+\s+([\d.]+) ns/op\s+(?:[\d.]+ MB/s\s+)?(\d+) B/op\s+(\d+) allocs/op',line)
  if m: buckets.setdefault(m[1],[]).append([float(m[2]),int(m[3]),int(m[4])])
 for k,v in buckets.items():
  print(k,len(v),*(statistics.median(x) for x in zip(*v)))
