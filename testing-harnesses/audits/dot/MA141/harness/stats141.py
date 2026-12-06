from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
for fn in sys.argv[1:]:
    f=Path(fn)
    results=defaultdict(list)
    for line in f.read_text().splitlines():
        if line.startswith("Benchmark"):
            key,_,ns,_,size,_,alloc,_=line.split()
            results[key.rsplit("-",1)[0]].append((int(ns),int(size),int(alloc)))
        if line.startswith(("RETAIN141","FILTERHEAP141")):
            _,key,*nums=line.split()
            results[key].append(tuple(map(int,nums)))
    print(f.name)
    for k,v in results.items():
        print(k, *(int(median(a[i] for a in v)) for i in range(len(v[0]))))
