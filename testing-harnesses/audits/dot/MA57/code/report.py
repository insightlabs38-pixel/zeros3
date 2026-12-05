#!/usr/bin/env python3
import csv
from pathlib import Path
with Path("raw/recheck-pairs.tsv").open() as f:
    data={(r["case"],r["mode"]):r for r in csv.DictReader(f,delimiter="\t")}
print("| Workload | Stock → selected, median time | Stock → selected, allocated/op |")
print("| --- | ---: | ---: |")
for case,label in [
    ("Build/65536/true","65,536-node survivor evaluator construction"),
    ("Invalidate/leaf","Leaf invalidation"),
    ("Invalidate/few","Narrow invalidation"),
    ("Invalidate/wide","1,024-dependent invalidation"),
    ("Invalidate/very-wide","12,000-dependent invalidation"),
    ("Read/1024/sparse","Sparse model, 1,024 components"),
    ("Read/96/whole","Whole model, 96 components"),
    ("Read/1024/whole","Whole model, 1,024 components"),
    ("Native","Warm authority optimizer, real modeled history"),
]:
    r=data[case,"selected"]
    a,b=[float(r[f]) for f in ("stock_ns","variant_ns")]
    sz1,sz2=[float(r[f]) for f in ("stock_B","variant_B")]
    div,unit=(1e6,"ms") if a>=1e6 else ((1e3,"µs") if a>=1e3 else (1,"ns"))
    size=f"{sz1/1e6:.2f} → {sz2/1e6:.2f} MB" if max(sz1,sz2)>=1e6 else f"{sz1:,.0f} → {sz2:,.0f} B"
    print(f"| {label} | {a/div:.2f} → {b/div:.2f} {unit} | {size} |")
