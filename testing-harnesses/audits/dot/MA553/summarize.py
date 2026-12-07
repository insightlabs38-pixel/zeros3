#!/usr/bin/env python3
from collections import Counter,defaultdict
from statistics import median
import re,sys
rows=defaultdict(list)
for line in open(sys.argv[1]):
    if 'MA553 family=' not in line: continue
    kv=dict(re.findall(r'(\w+)=(\S+)',line))
    if 'sha' not in kv: continue
    fields={k:int(v) for k,v in kv.items() if k not in ('family','sha')}
    assert fields['p1']+fields['p2']+fields['p4']+fields['p16']+fields['pLong']==fields['tf']
    assert fields['checks']==fields['tf']*fields['candidates']
    assert fields['hybridWork']<=fields['directWork']
    rows[kv['family']].append(fields)
assert len(rows)==3 and all(rows.values())
print('family\ttargets\texactMembership\tregionCandidatesMedian\ttargetFeatures\tpostings<=4\tpostings16+\tsketchExactKTargets\tsketchAllMedian\tstockFanout>=64\tindependentComparisonProxy\thybridComparisonProxy\thybridRatio')
for f,rr in sorted(rows.items()):
    total=Counter()
    for row in rr: total.update(row)
    print(f,len(rr),total['checks'],median(x['candidates'] for x in rr),total['tf'],sum(total[s] for s in ('p1','p2','p4')),total['pLong'],sum(x['sketchK']==8 for x in rr),median(x['sketchAll'] for x in rr),sum(x['sketchAll']>=64 for x in rr),total['directWork'],total['hybridWork'],f"{total['hybridWork']/max(1,total['directWork']):.4f}",sep='\t')
