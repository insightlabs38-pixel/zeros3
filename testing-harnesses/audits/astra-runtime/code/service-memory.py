"""Use simultaneous RSS and anonymous counts. The end observation is
immediately before forced GC, not the instantaneous high. Report the
gap from sampled total RSS high separately, retaining negative gaps
because statm and smaps_rollup observations need not match."""
import sys
from statistics import median
from collections import defaultdict
from pathlib import Path
rows=defaultdict(list)
for p in sys.argv[1:]:
    arm=before=sample=None
    for line in Path(p).read_text().splitlines():
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            assert arm is None
            arm=v['arm']
            group=v['set']
            start=None
            passed=False
        if line.startswith('samples='):
            assert start is not None and sample is None
            sample=int(v['highKiB'])
        if line.startswith('phase='):
            rss,anon=int(v['rssKiB']),int(v['anonKiB'])
            if v['stage']=='beforeGC':
                if v['phase']!='setup':
                    assert sample and before is None
                    before=[*start,anon,rss-anon,sample,sample-rss]
            else:
                assert v['stage']=='scavenged'
                start=[anon,rss-anon]
        if line.startswith('case='):
            assert arm and before
            rows[group,v['case'],arm].append([x/1024 for x in before+start])
            before=sample=None
        if line=='PASS':passed=True
        if line.startswith('probe=after'):
            assert passed and arm and start and not before and not sample
            arm=None
    assert arm is None
print('set spec arm n startAnon startOther beforeAnon beforeOther highTotal gap afterAnon afterOther allBeforeAnon allGaps (MiB)')
for spec,r in sorted(rows.items()):
    def sequence(i):return ','.join(f'{x[i]:.2f}' for x in r)
    print(*spec,len(r),*(round(median(k),2) for k in zip(*r)),sequence(2),sequence(5))
