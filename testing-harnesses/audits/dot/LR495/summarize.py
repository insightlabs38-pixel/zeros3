from collections import defaultdict
import sys
cohorts=defaultdict(dict)
for line in open(sys.argv[1]):
    if ' LR495 mixed=' not in line: continue
    d=dict(x.split('=',1) for x in line.split(' LR495 ',1)[1].split())
    k=d['mixed'],d['cohort'],int(d['cap'])
    assert d['lane'] not in cohorts[k]
    cohorts[k][d['lane']]=d
assert len(cohorts)==18
for (shape,cohort,budget),lanes in sorted(cohorts.items()):
    assert set(lanes)=={'old-id','digest256','digest4096','hindsight'}
    total={int(x['total_wrapper_bytes']) for x in lanes.values()}
    assert len(total)==1 and min(total)>0
    full=total.pop()
    print(f'mixed={shape} holdout={cohort} budget={budget} total={full}',
        *(f"{a}={100*int(x['covered_wrapper_bytes'])/full:.2f}%/{x['chosen_file_bytes']}B"
          for a,x in lanes.items()))
    assert all(int(x['chosen_file_bytes'])<=budget for x in lanes.values())
