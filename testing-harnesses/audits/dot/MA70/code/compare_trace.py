#!/usr/bin/env python3
import json
from pathlib import Path

def read(v, k):
    rows = []
    for line in Path(f'raw/window-{v}-{k}.txt').read_text().splitlines():
        if '"type":"trace"' in line:
            row = json.loads(line[line.index('{"'):])
            row.pop('ns', None)
            rows.append(row)
    return rows

for v in ('fuse','crc'):
    for k in ('exe','zip-stored'):
        baseline, experiment = read('stock',k), read(v,k)
        assert len(baseline) == 15 and experiment == baseline, (v,k)
        print(v,k,len(baseline),'exact stats rows')
