#!/usr/bin/env python3
"""Group a CPU profile's samples by the goroutine's root frame (from `go tool pprof -traces`)."""
import sys, re, subprocess, collections
out = subprocess.run(['go', 'tool', 'pprof', '-traces', sys.argv[1], sys.argv[2]], capture_output=True, text=True).stdout
agg = collections.Counter(); tot = 0.0
for block in out.split('-----------+-------------------------------------------------------')[1:]:
    lines = [l for l in block.strip('\n').split('\n') if l.strip()]
    if not lines: continue
    m = re.match(r'\s*([0-9.]+)(ms|s)\s+(.*)', lines[0])
    if not m: continue
    v = float(m.group(1)) / (1000 if m.group(2) == 'ms' else 1)
    frames = [lines[0][m.start(3):].strip()] + [l.strip() for l in lines[1:]]
    root = frames[-1]
    # name the work by the first main.* frame above a generic parallel helper
    key = root
    for f in reversed(frames):
        if f.startswith('main.') and not re.search(r'parallelFor|func\d+$|\.func\d', f):
            key = f; break
    agg[re.sub(r'\[.*\]', '', key)] += v; tot += v
for k, v in agg.most_common(int(sys.argv[3]) if len(sys.argv) > 3 else 14):
    print('%6.2fs %5.1f%%  %s' % (v, 100 * v / tot, k))
