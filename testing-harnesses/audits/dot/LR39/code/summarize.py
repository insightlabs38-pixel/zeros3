#!/usr/bin/env python3
import re, statistics as s
from pathlib import Path
modes=("stock","capacity","packed","packed-capacity")
pattern=re.compile(r"BenchmarkLR39Closure/(\S+)\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) arcs/op\s+([\d.]+) scans/op\s+(\d+) B/op\s+(\d+) allocs/op")
allrows={}
for i in range(1,5):
    for m in modes:
        for name,ns,arcs,scans,mem,alloc in pattern.findall(Path(f"raw/variant-{m}-{i}.txt").read_text()):
            allrows[i,m,name]=tuple(map(float,(ns,arcs,scans,mem,alloc)))
print("case\tvariant\tpairs\tbase_ns\tvariant_ns\tmed_pair_time\tmin_pair_time\tmax_pair_time\tbase_B\tvariant_B\tbase_allocs\tvariant_allocs\tarcs\tscans")
for name in sorted({k[2] for k in allrows}):
    for m in modes[1:]:
        pairs=[(allrows[i,"stock",name],allrows[i,m,name]) for i in range(1,5)]
        assert all(a[1:3]==b[1:3] for a,b in pairs)
        ratio=[b[0]/a[0] for a,b in pairs]
        vals=[name,m,len(ratio),s.median(a[0] for a,b in pairs),s.median(b[0] for a,b in pairs),
              *[round(x,4) for x in (s.median(ratio),min(ratio),max(ratio))],
              s.median(a[3] for a,b in pairs),s.median(b[3] for a,b in pairs),
              s.median(a[4] for a,b in pairs),s.median(b[4] for a,b in pairs),
              pairs[0][0][1],pairs[0][0][2]]
        print(*vals,sep="\t")
