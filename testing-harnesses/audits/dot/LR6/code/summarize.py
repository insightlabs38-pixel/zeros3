import re
import sys
from collections import defaultdict
from pathlib import Path

rows=defaultdict(list)
rx=re.compile(r'LAYOUT (\S+) (\S+) archive=(\d+) frames=(\d+) p50=(\d+) p95=(\d+) max=(\d+) aligned_p95=(\d+) decoded_p95=(\d+) wide_p95=(\d+) tiles=(\[.*\])')
for l in Path(sys.argv[1]).read_text().splitlines():
    if m:=rx.search(l):
        family,mode,*rest=m.groups()
        rows[family].append((mode,*map(int,rest[:-1]),rest[-1]))
print("family\tlayout\tarchive_B\tframes\tp50_B\tp95_B\tmax_B\taligned_p95_B\tdecoded_p95_B\twide_p95_B\ttile_counts_4_16_32_64\tbest_feasible_fixed\tdelta_vs_best_fixed_pct")
assert len(rows)==6
for fam,arr in rows.items():
    assert len(arr)==6
    feasible=[(r[1],r[0]) for r in arr if r[0].startswith("fixed-") and r[5]<=16384]
    assert feasible,(fam,arr)
    best,base=min(feasible)
    for r in arr:
        print(fam,*r,base,f"{100*(r[1]/best-1):.3f}",sep="\t")
