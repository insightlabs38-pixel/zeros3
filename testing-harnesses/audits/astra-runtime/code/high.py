"""Retain the paired service peaks, starting RSS and live heap after
scavenging. A peak includes memory from the previous cell. CPU and
request mix may differ between arms. Never treat a delta in allocation
as a measured footprint change."""
from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
rows=defaultdict(list)
for path in sys.argv[1:]:
    arm=peak=mem=None
    for line in Path(path).read_text().splitlines():
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            assert arm is None
            arm=v
        if line.startswith('samples='):
            peak=v
        if line.startswith('phase=') and v['stage']=='scavenged' and v['phase']!='setup':
            mem=v
        if line.startswith('case=') and peak:
            assert arm and mem and mem['phase']==v['case']
            rows[arm['set'],v['case'],arm['arm']].append([
                int(peak['startKiB'])/1024,int(peak['highKiB'])/1024,
                int(mem['rssKiB'])/1024,int(mem['heapAllocB'])/2**20,
                int(peak['heldMaxB'])/2**20,int(peak['busyMax']),int(peak['fgMax']),
                float(v['heapBop'])/2**20])
            peak=mem=None
        if line=='PASS':
            assert arm and not peak
            arm=None
    assert arm is None
print('set case arm runs startMiB peakMiB afterMiB liveMiB heldMaxMiB busy fg allocMiBop allPeaksMiB')
for k,a in sorted(rows.items()):
    print(*k,len(a),*(f'{median(x):.2f}' for x in zip(*a)),','.join(f'{r[1]:.2f}' for r in a))
