from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
for name in sys.argv[1:]:
    cases=defaultdict(list)
    for l in Path(name).read_text().splitlines():
        if l.startswith("Benchmark"):
            key,_,ns,_,mem,_,count,_=l.split()
            cases[key.rsplit("-",1)[0]].append((float(ns),int(mem),int(count)))
    print(Path(name).name, "cases",len(cases),"samples",sum(map(len,cases.values())))
    for k,v in cases.items():
        print(k,*(round(median(x[i] for x in v),2) for i in range(3)))
