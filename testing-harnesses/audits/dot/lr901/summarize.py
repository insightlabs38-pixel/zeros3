from pathlib import Path
from collections import defaultdict
from statistics import median
import re

rows=defaultdict(list)
src=Path(__file__).resolve().parent/"receipts/bench.log"
for l in src.read_text().splitlines():
    m=re.match(r"BenchmarkLR901/(\w+)/width=(\d+)/arm=(\d+)\s+\d+\s+(\d+) ns/op",l)
    if m: rows[m[1],int(m[2]),int(m[3])].append(int(m[4]))
assert len(rows)==108 and all(len(v)==3 for v in rows.values())
print("corpus\twidth\tstock_ns\tprefix_ns\tperiodic_ns\tany_ns\tdense_ns\tstock2_ns\tany_ratio\tdense_ratio")
for name,w in dict.fromkeys((name,w) for name,w,_ in rows):
    m=[median(rows[name,w,a]) for a in range(6)]
    b=(m[0]+m[-1])/2
    print(name,w,*m,f"{m[3]/b:.3f}",f"{m[4]/b:.3f}",sep="\t")
