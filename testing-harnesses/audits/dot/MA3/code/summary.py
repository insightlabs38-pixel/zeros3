import collections
import re
import statistics
import sys

rows = collections.defaultdict(dict)
for line in open(sys.argv[1]):
    if line.startswith("# "):
        _,run,variant=line.split()
        continue
    m=re.match(r'BenchmarkMA3Run/(\w+)/(\w+)-4\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',line)
    if m:
        size,lane,ns,b,a=m.groups()
        rows[size,lane][run,variant]=(float(ns),int(b),int(a))
assert len(rows)==12,len(rows)
print("rows\tlane\tvariant\tbase_ns\tvariant_ns\tpaired_ratio_median\tpaired_ratio_min\tpaired_ratio_max\tbase_B_per_op\tvariant_B_per_op\tbase_allocs\tvariant_allocs")
for (size,lane),obs in rows.items():
    for kind in (("open",) if lane=="open" else ("span","short")):
        first=[obs[str(r),"base"] for r in range(1,8)]
        second=[obs[str(r),kind] for r in range(1,8)]
        median=statistics.median
        rat=[b[0]/a[0] for a,b in zip(first,second)]
        print(size[1:],lane,kind,*[f"{x:.3f}" for x in [median(x[0] for x in first),median(x[0] for x in second),median(rat),min(rat),max(rat)]],median(x[1] for x in first),median(x[1] for x in second),median(x[2] for x in first),median(x[2] for x in second),sep="\t")
