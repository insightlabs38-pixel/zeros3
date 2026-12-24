"""Paced lab cell breakdown, one row per measured instance.
MaxRSS is cumulative. Sampled highs are approximate service peaks.
Keep three distinct instruments separate (pack runs, individual records,
sparse windows). A trace-off cell has no pack measurements. OS transfers
apply to both endpoints and may include unrelated work in the process."""
from pathlib import Path
import sys
keys='periods throttled throttledUS gcRuns gcPauseUS samples startKiB highKiB heldMaxB heldMeanB busyMax helpersMax fgMax'.split()
counts='syscr syscw diskR diskW chunkHits misses admits evictions records storedB logicalB recordReadNS recordDecodeNS winReads winB'.split()
print('set case arm MBs cpuUSop totalHwmKiB',*keys,'runBop runReadsOp',*(k+'Op' for k in counts))
for path in sys.argv[1:]:
    group=None
    for line in Path(path).read_text().splitlines():
        def fields():
            return dict(p.split('=',1) for p in line.split() if '=' in p)
        if line.startswith('arm='):
            assert group is None
            group=fields()
            rows=[]
            meta={}
        if line.startswith(('periods=','gcRuns=','samples=','chunkHits=','records=')):
            meta.update(fields())
        if line.startswith('case='):
            v=fields()
            n=int(v['case'].split('/')[-1].split('+')[0])
            assert 'periods' in meta and 'chunkHits' in meta and 'gcRuns' in meta
            meta.update(v)
            traced=group['NOTRACE']=='0'
            assert traced==('records' in meta)
            rows.append([group['set'],v['case'],group['arm'],v['MBs'],v['cpuUSop'],v['rssKiB'],
                         *(meta.get(k,'-') for k in keys),
                         *(v[k] if traced else '-' for k in ('packBop','preads')),
                         *(f"{int(meta[k])/n:.2f}" if k in meta else '-' for k in counts)])
            meta={}
        if line=='PASS':
            assert rows and not meta
            for row in rows:print(*row)
            group=None
    assert group is None,path
