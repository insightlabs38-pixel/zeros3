#!/usr/bin/env python3
import collections,pathlib,re,statistics,sys
path=pathlib.Path(sys.argv[1]); what=sys.argv[2]
rows=collections.defaultdict(list)
glob='bench-*-*.log' if what=='stage' else 'index-bench-*-*.log'
rx=re.compile(r'(BenchmarkMA122\w+/\S+)\s+\d+\s+(\d+) ns/op.*?\s+(\d+) B/op\s+(\d+) allocs/op')
for f in sorted(path.glob(glob)):
    mode=f.stem.split('-',2 if what=='stage' else 3)[-1]
    for l in f.read_text().splitlines():
        m=rx.search(l)
        if m:rows[mode,m[1]].append(tuple(map(int,m.groups()[1:])))
med={k:tuple(statistics.median(v) for v in zip(*r)) for k,r in rows.items()}
print('mode\tcase\ttrials\tns\tallocated_B\tallocs\tns_ratio\tB_delta')
for (m,k),(n,b,a) in sorted(med.items()):
    base=med.get(('base',k))
    if base:print(f'{m}\t{k}\t{len(rows[m,k])}\t{n:.0f}\t{b:.0f}\t{a:.0f}\t{n/base[0]:.5f}\t{b-base[1]:.0f}')
