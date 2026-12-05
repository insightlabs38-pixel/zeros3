from pathlib import Path
from statistics import median
import csv
import re
R=Path("raw")
def grab(mode,i):
    s=(R/f"part-{mode}-{i}.txt").read_text()
    return {(shape,int(n)):(float(ns),int(b),int(a)) for shape,n,ns,b,a in re.findall(r'BenchmarkMA60Partition/([a-z]+)/(\d+)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',s)}
modes=("stock","owner","flat","combined")
runs={m:[grab(m,i) for i in range(1,5)] for m in modes}
w=csv.writer(__import__("sys").stdout,delimiter="\t",lineterminator="\n")
w.writerow("shape nodes mode pairs stock_ns variant_ns med_ratio min_ratio max_ratio stock_B variant_B stock_allocs variant_allocs".split())
for key in sorted(runs['stock'][0]):
    for mode in modes[1:]:
        a=[x[key] for x in runs['stock']]
        b=[x[key] for x in runs[mode]]
        rs=[z[0]/x[0] for x,z in zip(a,b)]
        w.writerow([*key,mode,len(a),median(x[0] for x in a),median(x[0] for x in b),round(median(rs),4),round(min(rs),4),round(max(rs),4),
                  median(x[1] for x in a),median(x[1] for x in b),median(x[2] for x in a),median(x[2] for x in b)])
