"""Summarize the FS-level cost and pack-level I/O without mixing units."""
import re
from pathlib import Path

rows = {}
for line in Path(__file__).with_name('raw').joinpath('native.log').read_text().splitlines():
    hit = re.search(r'LR534 (physical|bound|estimate|applied) ', line)
    if not hit:
        continue
    row = dict(re.findall(r'(\w+)=(\w+)', line[hit.end():]))
    group = rows.setdefault((row['compact'], int(row['cap'])), {})
    kind = hit[1]
    if kind == 'physical':
        group[row['stage']] = int(row['total_blocks'])
    elif kind == 'estimate':
        group.setdefault('thresholds', {})[int(row['maxlive'])] = {
            k: int(row[k]) for k in ('selected','replacement','net')}
    else:
        group[kind] = {k: int(v) for k,v in row.items() if k not in ('compact','cap')}
for key, group in sorted(rows.items()):
    print(key, group)
