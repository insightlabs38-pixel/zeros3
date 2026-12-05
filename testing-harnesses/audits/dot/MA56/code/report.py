#!/usr/bin/env python3
"""Build the selected result table from paired engine benchmarks."""
import csv
from pathlib import Path

def pairs(name):
    with Path("raw",name).open() as stream:
        return {(row["case"], row["mode"]):row for row in csv.DictReader(stream,delimiter="\t")}

rows=pairs("recheck-pairs.tsv")
print("| Workload | Stock → selected, time | Stock → selected, allocated/op |")
print("| --- | ---: | ---: |")
for key, label, unit, scale, places in [
    ("Key/tiny","Tiny closure key","ns",1e6,0),
    ("Key/shared","Shared closure key","ns",1e6,0),
    ("Key/wide","Wide closure key","µs",1e3,2),
    ("Key/rawtail","Pathological raw terminal fanout","µs",1e3,2),
    ("Key/refusal","Over-cap selected closure refusal","µs",1e3,2),
    ("Save/8192/sparse","8,192-row save, sparse used group","ms",1,2),
    ("Save/131169/sparse","131,169-row save, sparse used group","ms",1,2),
    ("Save/131169/compressible","131,169-row save, high redundancy","ms",1,2),
    ("Prefix/sparse","393,216-row save, sparse used group","ms",1,2),
    ("Prefix/dense-ties","393,216-row save, forced equal first byte","ms",1,2),
    ("Native","Warm native authority optimizer","ms",1,3),
]:
    r=rows[key,"selected"]
    a,b=[float(r[f])*scale for f in ("stock_ms","variant_ms")]
    x,y=[int(float(r[f])) for f in ("stock_B","variant_B")]
    size=f"{x:,} → {y:,} B" if max(x,y)<1e6 else f"{x/1e6:.2f} → {y/1e6:.2f} MB"
    print(f"| {label} | {a:.{places}f} → {b:.{places}f} {unit} | {size} |")
