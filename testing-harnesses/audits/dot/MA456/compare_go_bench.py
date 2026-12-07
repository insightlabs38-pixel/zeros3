#!/usr/bin/env python3
"""Compare chronological A/B and B/A timing pairs; negative is cheaper."""
import statistics
import sys

def bench(p):
    rows = {}
    for line in open(p):
        if not line.startswith("Benchmark") or "ns/op" not in line:
            continue
        name, iterations, value, unit, *_ = line.split()
        assert unit == "ns/op", line
        parts = line.split()
        rows.setdefault(name, []).append((float(value),int(parts[parts.index("B/op")-1]),int(parts[-2])))
    return rows

x,y = map(bench,sys.argv[1:3])
assert x and x.keys() == y.keys()
print("benchmark\tA_ns\tB_ns\tB/A-1_pct\tAB_pct\tBA_pct\tA_alloc_B\tB_alloc_B\tA_allocs\tB_allocs")
for k, a in x.items():
    b = y[k]
    assert len(a) == len(b) and len(a) % 2 == 0
    h = len(a)//2
    med = lambda rows:statistics.median(v[0] for v in rows)
    pct = lambda aa,bb:(med(bb)/med(aa)-1)*100
    print(k,round(med(a)),round(med(b)),round(pct(a,b),2),round(pct(a[:h],b[:h]),2),round(pct(a[h:],b[h:]),2),*[round(statistics.median(v[j] for v in z)) for j in (1,2) for z in (a,b)],sep="\t")
