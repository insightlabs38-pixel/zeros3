#!/usr/bin/env python3
"""Copy small result files from the scratch workspace into the published raw/ directory.

Only result files (matrix rows, lane summaries, check and test outputs), each under 1 MiB; proxy request logs,
stores and server logs stay in scratch. Throwaway loopback test credentials are redacted on the way."""
import os, re, sys
SRC, DST = sys.argv[1], sys.argv[2]
EXT = ('.jsonl', '.out', '.tsv', '.txt', 'check.json')
SKIP = {'proxy.jsonl'}
red = [(re.compile(r'AKF24[0-9A-Za-z]+'), 'AKF24<redacted>'),
       (re.compile(r'(-secret-key[ =]|"sk"\s*:\s*"|-sk[ =])[0-9a-fA-F]{16,}'), r'\1<redacted>'),
       (re.compile(r'(-access-key[ =]|-ak[ =])[A-Za-z0-9]{8,}'), r'\1<redacted>')]
n = b = 0
for d, dirs, files in os.walk(SRC):
    rel = os.path.relpath(d, SRC)
    if rel.startswith('raw-superseded') or '.store' in rel or rel.count(os.sep) > 1:
        dirs[:] = []
        if rel.startswith('raw-superseded'):
            pass
        continue
    for f in files:
        p = os.path.join(d, f)
        if f in SKIP or not f.endswith(EXT) or os.path.getsize(p) > 1 << 20:
            continue
        t = open(p, 'rb').read().decode('utf-8', 'replace')
        for r, s in red:
            t = r.sub(s, t)
        q = os.path.join(DST, rel, f)
        os.makedirs(os.path.dirname(q), exist_ok=True)
        open(q, 'w').write(t)
        n += 1; b += len(t)
print(f'{n} files, {b} bytes')
