from collections import defaultdict
from statistics import median
import csv,sys
d=defaultdict(list)
for r in csv.DictReader(open(sys.argv[1]),delimiter='\t'):
    v=[int(r[k]) for k in ('p50_ns','p95_ns','gc_cycles','pause_ns','bytes_allocated','allocations','idle_bytes')]
    d[r['arm'],r['gc']].append(v)
print('arm\tgc\tp50_ns\tp95_ns\tgc_cycles\tpause_ns\tbytes_allocated\tallocations\tidle_bytes')
for (a,g),rows in d.items():
    assert len(rows)==3
    print(a,g,*[int(median(z)) for z in zip(*rows)],sep='\t')
