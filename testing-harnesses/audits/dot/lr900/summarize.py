from collections import defaultdict
from statistics import median
from pathlib import Path
import re

rows=defaultdict(list)
for text in Path(__file__).with_name("receipts").joinpath("bench.log").read_text().splitlines():
    m=re.match(r"BenchmarkFrozenBoundary/(\w+)/arm=(\d+)\s+\d+\s+(\d+) ns/op",text)
    if m: rows[m[1],int(m[2])].append(int(m[3]))
assert len(rows)==40 and all(len(v)==4 for v in rows.values())
print("corpus\tstock\tprefix\tperiodic_1K\tstock_dispatch\tduplicate_stock (ms)")
for k in dict.fromkeys(k for k,_ in rows):
    print(k,*(f"{median(rows[k,a])/1e6:.3f}" for a in range(5)),sep="\t")
