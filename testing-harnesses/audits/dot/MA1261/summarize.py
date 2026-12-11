from pathlib import Path
from collections import defaultdict
from statistics import median
import re

rows = defaultdict(dict)
for line in (Path(__file__).parent / 'raw/focused.log').read_text().splitlines():
    if 'verified=' not in line:
        continue
    d = dict(re.findall(r'(\w+)=([^ ]+)', line[line.index('lane='):]))
    lane = d.pop('lane')
    pair, mode = int(d.pop('pair')), int(d.pop('mode'))
    assert mode not in rows[lane, pair]
    rows[lane, pair][mode] = {k: int(v) for k, v in d.items()}

assert len(rows) == 16 and all(set(v) == {0, 1} for v in rows.values())
for lane in sorted({lane for lane, _ in rows}):
    data = [rows[lane, i] for i in range(4)]
    print(lane)
    assert all(a[0]['verified'] == a[1]['verified'] and a[0]['body'] == a[1]['body']
               and a[0]['puts'] == a[1]['puts'] for a in data)
    for k in ("source", "reads", "body", "verified", "puts", "gets", "alloc", "elapsed"):
        before, after = [[a[mode][k] for a in data] for mode in range(2)]
        ratios = [y/x for x,y in zip(before,after) if x]
        print(f"{k}: median {median(before)} -> {median(after)}; "
              + (f"paired {median(ratios):.4f} [{min(ratios):.4f},{max(ratios):.4f}]"
                 if ratios else "zero baseline"))
