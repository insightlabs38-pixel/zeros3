from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys

rows = defaultdict(list)
for p in Path(sys.argv[1]).glob("*.txt"):
    for line in p.read_text().splitlines():
        h = re.fullmatch(r'lane=(\w+) pair=(\d+) version=([a-z]+)', line)
        if h:
            lane, pair, variant = h.groups()
        r = re.match(r'(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op', line)
        if r:
            case, ns, mem, alloc = r.groups()
            rows[lane,case,variant].append((float(ns),int(mem),int(alloc)))
print('variant\tbenchmark\tbase_ns\tnew_ns\tpaired_pct\tpair_min_pct\tpair_max_pct\tbase_B\tnew_B\tbase_allocs\tnew_allocs')
for lane,case,variant in sorted(rows):
    if variant == "base":
        continue
    a,b=rows[lane,case,'base'],rows[lane,case,variant]
    assert len(a)==len(b)==5,(lane,case,len(a),len(b))
    ds=[100*(y[0]/x[0]-1) for x,y in zip(a,b)]
    ab=[list(map(median,zip(*seq))) for seq in (a,b)]
    print(f'{variant}\t{case}\t{ab[0][0]:g}\t{ab[1][0]:g}\t{median(ds):.2f}\t{min(ds):.2f}\t{max(ds):.2f}\t{ab[0][1]}\t{ab[1][1]}\t{ab[0][2]}\t{ab[1][2]}')
