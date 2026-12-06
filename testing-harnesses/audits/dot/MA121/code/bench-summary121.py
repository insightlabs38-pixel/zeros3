#!/usr/bin/env python3
import collections,pathlib,re,statistics,sys
root=pathlib.Path(sys.argv[1]); rows=collections.defaultdict(list)
for file in sorted(root.glob('bench-*-*.log')):
    for l in file.read_text().splitlines():
        m=re.match(r'BenchmarkMA121Stages/(.+?)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',l)
        if m:
            rows[file.stem.split('-',2)[2],m[1]].append((float(m[2]),int(m[3]),int(m[4])))
med={k: tuple(statistics.median(col) for col in zip(*v)) for k,v in rows.items()}
print('mode\tcell\ttrials\tns\tB\tallocs\tns_ratio\tB_delta\talloc_delta')
for (v,c),(ns,b,a) in sorted(med.items()):
    base=med.get(('base',c))
    if base: print(f'{v}\t{c}\t{len(rows[v,c])}\t{ns:.1f}\t{b:.0f}\t{a:.0f}\t{ns/base[0]:.4f}\t{b-base[1]:.0f}\t{a-base[2]:.0f}')
