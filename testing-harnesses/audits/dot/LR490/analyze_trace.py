"""Extra cross-arm checks from the LR490 focused test receipt."""
import sys
from collections import defaultdict
positions=defaultdict(set)
combined=defaultdict(lambda: {'requests':0,'late':0,'work':set(),'overlap_n':[]})
for line in open(sys.argv[1]):
    mark=' LR490 mixed='
    if mark not in line: continue
    d=dict(x.split('=',1) for x in ('mixed='+line.split(mark,1)[1]).split())
    key=(d['mixed'],d['arm'])
    pair=int(d['pair'])
    assert pair not in positions[key]
    positions[key].add(pair)
    c=combined[key]
    c['requests'] += int(d['burst_n'])+int(d['quiet_n'])
    c['late'] += int(d['miss15ms'])
    c['work'].add(tuple(map(int,(d['packs_written'],d['packs_retired'],d['bytes_written'],d['net_reclaimed']))))
    c['overlap_n'].append(int(d['overlap_n']))
assert len(positions)==8 and all(v==set(range(4)) for v in positions.values())
for k,c in sorted(combined.items()):
    print(*k,c['requests'],c['late'],sorted(c['work']),min(c['overlap_n']),max(c['overlap_n']))
