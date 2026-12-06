#!/usr/bin/env python3
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
d=defaultdict(list)
for file in sys.argv[1:]:
    for l in Path(file).read_text().splitlines():
        if l.startswith("LR88\t"):
            _,family,lane,rep,mode,n,b,reads,us=l.split("\t")
            d["pread",family+"/"+lane,mode].append((int(n),int(reads),int(b),int(us)))
        if l.startswith("RGET88\t"):
            _,cache,rep,mode,n,reads,b,us=l.split("\t")
            d["loopback-GET",cache,mode].append((int(n),int(reads),int(b),int(us)))
print("layer lane mode samples records_med reads_med bytes_med time_us_med min_reads max_reads".replace(" ","\t"))
for key, rows in sorted(d.items()):
    n,r,b,u=zip(*rows)
    assert len(set(n))==1,(key,n)
    print(*key,len(rows),median(n),median(r),median(b),median(u),min(r),max(r),sep="\t")
