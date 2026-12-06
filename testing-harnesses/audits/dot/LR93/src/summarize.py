#!/usr/bin/env python3
import collections, statistics, sys
from pathlib import Path
print('receipt\ttype\tcase\tmode\tn\tmedian_ms\tpaired_elapsed_ratio\tmedian_alloc_B\tallocated_ratio\ttrained_B\theld_B')
for path in map(Path,sys.argv[1:]):
    seen=collections.Counter()
    g=collections.defaultdict(dict)
    for l in path.read_text().splitlines():
        s=l.split()
        if not s or s[0] not in {'LR93TRAIN','LR93STRESS','LR93SELECT','LR93PACK'}:
            continue
        kind,c=s[:2]; ispack=kind=='LR93PACK'
        m=s[2] if ispack else s[3]
        rep=seen[kind,c,m];seen[kind,c,m]+=1
        values=tuple(map(int,s[3:9])) if ispack else tuple(map(int,s[4:6]))
        g[kind,c].setdefault(m,[]).append(values)
    for (kind,c), modes in g.items():
        b=modes['base']
        for m,v in modes.items():
            n=len(v)
            assert len(b)==n
            ms=statistics.median(t[0] for t in v)/1e6
            r=statistics.median(p[0]/q[0] for p,q in zip(v,b)) if not kind=='LR93PACK' and all(q[0] for q in b) else ''
            ab=statistics.median(t[1] for t in v)
            ar=statistics.median(p[1]/q[1] for p,q in zip(v,b)) if not kind=='LR93PACK' and all(q[1] for q in b) else ''
            train,held=(v[0][4],v[0][5]) if kind=='LR93PACK' else ('','')
            print(f'{path.stem}\t{kind}\t{c}\t{m}\t{n}\t{ms:.3f}\t{r if r=="" else f"{r:.3f}"}\t{ab:.0f}\t{ar if ar=="" else f"{ar:.3f}"}\t{train}\t{held}')
