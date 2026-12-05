#!/usr/bin/env python3
import csv
from pathlib import Path
with Path("raw/recheck-pairs.tsv").open() as f:
    rows={(x["case"],x["mode"]):x for x in csv.DictReader(f,delimiter="\t")}
print("| Workload | Stock → selected median | Allocated/op |")
print("| --- | ---: | ---: |")
for name,display in [
 ("Rank/47/true","47 tied sketch candidates"),
 ("Rank/2048/true","2,048 tied sketch candidates"),
 ("Rank/32768/true","32,768 tied sketch candidates"),
 ("Rank/32768/false","32,768 mixed-score sketch candidates"),
 ("Build/all","Native text-wide graph, all keys"),
 ("Build/text-wide-01","Native text-wide graph, scoped"),
]:
    row=rows[name,"selected"]
    a,b=[float(row[f]) for f in ("stock_ns","variant_ns")]
    x,y=[float(row[f]) for f in ("stock_B","variant_B")]
    d,u=(1e6,"ms") if a>=1e6 else (1e3,"µs")
    val=f"{x/1e6:.2f} → {y/1e6:.2f} MB" if max(x,y)>=1e6 else f"{x:,.0f} → {y:,.0f} B"
    print(f"| {display} | {a/d:.2f} → {b/d:.2f} {u} | {val} |")
