#!/usr/bin/env python3
"""Report medians from the three-arm native multipart paging benchmarks."""
import argparse
import collections
import pathlib
import re
import statistics

p=argparse.ArgumentParser(description=__doc__)
p.add_argument("log",type=pathlib.Path)
p.add_argument("benchmark",choices=("MA2407PartPage","MA2408UploadList"))
a=p.parse_args()
cases=collections.defaultdict(list)
prefix="Benchmark"+a.benchmark+"/"
for line in a.log.read_text().splitlines():
    if not line.startswith(prefix): continue
    fields=line.split()
    key=re.fullmatch(r"([a-z0-9-]+)/([012])-\d+",fields[0].removeprefix(prefix))
    assert key,line
    metrics=dict(zip(fields[3::2],fields[2::2],strict=True))
    cases[key.group(1),int(key.group(2))].append(tuple(float(metrics[k]) for k in ("ns/op","B/op","allocs/op")))
names=("dense-small","dense-tail","spread","mixed","tiny","full") if a.benchmark=="MA2407PartPage" else ("flat-first","flat-late","prefix-late","grouped-late","zero")
assert set(cases)=={(n,m) for n in names for m in range(3)}
assert all(len(v)==5 for v in cases.values())
print("shape,mode,ns,bytes,allocs,ns_over_stock,bytes_over_stock")
for name in names:
    med=[tuple(statistics.median(x) for x in zip(*cases[name,m])) for m in range(3)]
    for mode,v in enumerate(med):
        print(name,mode,f"{v[0]:g}",int(v[1]),int(v[2]),f"{v[0]/med[0][0]:.4f}",f"{v[1]/med[0][1]:.4f}" if med[0][1]>0 else "NA",sep=",")
