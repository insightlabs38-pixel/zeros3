from pathlib import Path
from collections import defaultdict
from statistics import median
import re

rows = defaultdict(dict)
for line in (Path(__file__).parent / 'raw/focused.log').read_text().splitlines():
    if 'requests=1 ' not in line:
        continue
    d = dict(re.findall(r'(\w+)=([^ ]+)', line[line.index('records='):]))
    records, pair, mode = (int(d.pop(k)) for k in ('records', 'pair', 'mode'))
    rows[records, pair][mode] = d

assert len(rows) == 15 and all(set(v) == {0,1,2} for v in rows.values())
for n in sorted({k[0] for k in rows}):
    data = [rows[n, i] for i in range(5)]
    assert all(len({tuple(a[k] for k in ('bytes','requests','source','sha')) for a in w.values()}) == 1 for w in data)
    for k in ('alloc', 'wall_ns'):
        values = [[int(v[m][k]) for v in data] for m in range(3)]
        print(n, k, [median(v) for v in values],
              [f"{median([y/x for x,y in zip(values[0], w)]):.3f}" for w in values[1:]])
