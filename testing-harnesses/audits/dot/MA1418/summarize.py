"""Summarize native paired seal timings; verify paired physical lengths."""
from collections import defaultdict
from statistics import median
import sys

inputs = {
    'MA1418': (('version','records'), 'finish_ns','finish_alloc'),
    'MA1416': (('v1','n'), 'seal_ns','seal_alloc'),
}
name=sys.argv[1]
group, timing, allocated=inputs[name]
rows=defaultdict(dict)
for line in open(sys.argv[2]):
    marker=' '+name+' '
    if marker not in line:
        continue
    d=dict(x.split('=',1) for x in line.split(marker,1)[1].split())
    if not all(k in d for k in (*group, 'pair', 'mode',timing,allocated)):
        continue
    key=tuple(d[k] for k in group)
    run=int(d['pair']),int(d['mode'])
    assert run not in rows[key]
    rows[key][run]=d
assert len(rows)=={'MA1418':14,'MA1416':4}[name]
for group, g in sorted(rows.items()):
    pairs=sorted(set(p for p,_ in g))
    assert pairs==list(range(len(pairs))) and len(g)==2*len(pairs)
    assert len(set(x['pack_bytes'] for x in g.values()))==1
    per_arm=[]
    for arm in (0,1):
        per_arm.append(tuple(round(median(int(g[p,arm][k]) for p in pairs))
                             for k in (timing,allocated)))
    wins=sum(int(g[p,1][timing]) < int(g[p,0][timing]) for p in pairs)
    saved=[int(g[p,0][allocated])-int(g[p,1][allocated]) for p in pairs]
    print(*group, f'{timing}={per_arm[0][0]}->{per_arm[1][0]}',
          f'{allocated}={per_arm[0][1]}->{per_arm[1][1]}',
          f'wins={wins}/{len(pairs)}', f'bytes_saved_min={min(saved)}')
