import glob
import os
import re
import statistics
import sys
from collections import defaultdict
print('experiment\tvariant\tbenchmark\tns/op\tbytes/op\tallocs/op\tprocesses')
for d in sys.argv[1:]:
    b=defaultdict(list)
    for f in glob.glob(os.path.join(d, '*.txt')):
        lane=os.path.basename(f).split('.')[0].rsplit('-',1)[0]
        for l in open(f):
            m=re.match(r'^(Benchmark\S+)\s+\d+\s+(\S+) ns/op(?:\s+\S+ MB/s)?\s+(\d+) B/op\s+(\d+) allocs/op',l)
            if m: b[lane,m[1]].append((float(m[2]),int(m[3]),int(m[4])))
    for (lane,name),cells in sorted(b.items()):
        print(os.path.basename(d),lane,name,*(statistics.median(c) for c in zip(*cells)),len(cells),sep='\t')
