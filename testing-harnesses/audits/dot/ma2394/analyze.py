#!/usr/bin/env python3
import collections, pathlib, statistics, sys
p = pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/native.log'
data=collections.defaultdict(dict)
for line in p.read_text().splitlines():
    if 'MA2394 row ' not in line: continue
    r=dict(w.split('=', 1) for w in line.split('MA2394 row ',1)[1].split())
    group=data[r['family'], int(r['budget'])]
    key=int(r['rep']), int(r['mode'])
    assert key not in group
    group[key]=r
assert set(data)=={(f,b) for f in ('generated','zstd-source') for b in (24,96)}
metrics='builds hits decoded kept plan_hits pooled alloc peakRSS cpu wall'.split()
for group, rows in sorted(data.items()):
    assert set(rows)=={(r,m) for r in range(3) for m in range(2)}
    assert len({r['sha'] for r in rows.values()})==1 and all(int(r['applied'])==3 for r in rows.values())
    print(group)
    print('mode', *metrics)
    for mode in range(2):
        print(mode, *(int(statistics.median(int(rows[r,mode][k]) for r in range(3))) for k in metrics))
    print('paired-candidate-over-stock', *(
        f'{statistics.median(int(rows[r,1][k])/int(rows[r,0][k]) for r in range(3)):.4f}' 
        for k in ('pooled','alloc','peakRSS','cpu','wall')))
