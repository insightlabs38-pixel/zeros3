#!/usr/bin/env python3
import collections, statistics, sys
from pathlib import Path

print('workers\tcase\tmode\tn\tbase_ms\tmode_ms\tpaired_ratio\tbase_bytes\tmode_bytes\tbase_allocs\tmode_allocs\treads\tdict_B')
for path in map(Path,sys.argv[1:]):
    if path.read_text().splitlines().count('PASS') != 1:
        continue
    rows=collections.defaultdict(dict); repidx=0
    for ln in path.read_text().splitlines():
        if ln.startswith('=== RUN'):
            repidx+=1
        if not ln.startswith('MA155 '):
            continue
        s=ln.split()
        rows[repidx,s[1],s[2]][s[3]]=tuple(map(int,s[4:10]))
    assert len(rows)==24
    for case in ('logs','legacy-nil','wide-mixed','no-probes'):
        base=[row['base'] for (_, c, _), row in rows.items() if c==case]
        for mode in ('scratch','nil','construct','score','combined'):
            new=[row[mode] for (_, c, _), row in rows.items() if c==case]
            assert len(new)==len(base)==6
            def med(v,i): return statistics.median(x[i] for x in v)
            r=statistics.median(y[0]/x[0] for x,y in zip(base,new))
            print(f'{path.stem[-1]}\t{case}\t{mode}\t{len(base)}\t{med(base,0)/1e6:.3f}\t{med(new,0)/1e6:.3f}\t{r:.3f}\t{med(base,1):.0f}\t{med(new,1):.0f}\t{med(base,2):.0f}\t{med(new,2):.0f}\t{med(new,3):.0f}\t{med(new,4):.0f}')
