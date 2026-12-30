"""Count relinquished suffix records. The prefix was already processed.
Offered minus taken records are discarded work avoided after consumer
departure. They can include raw records and do not imply saved CPU time.
Counters include all handlers, including late exits after a preview."""
from pathlib import Path
import sys
print('set case n pickups offered taken discarded takenMiB planned packMiB diskMiB first95 p99 cpuMS throttledMS')
for f in sys.argv[1:]:
    lines=Path(f).read_text().splitlines()
    assert lines.count('PASS') in (8,10) and lines[-1].startswith('probe=after')
    runs=0
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            arm=v['arm']
            group=v['set']
            assert v['NOTRACE']=='0'
            runs+=int(arm=='DR')
        if arm!='DR':continue
        if line.startswith('cohort='):c=v
        if line.startswith('decode='):d=v
        if line.startswith('periods='):throttle=int(v['throttledUS'])/1e3
        if not line.startswith('case='):continue
        case=v['case']
        assert case==d['decode']==c['cohort']
        n=int(case.split('/')[-1])
        tasks,offered,taken,size=[int(c[k]) for k in ('shares','groups','refused','capacities')]
        total=int(d['records'])
        assert 0<=taken<=offered<=total and tasks<=offered
        print(group,case,n,tasks,offered,taken,offered-taken,round(size/2**20,4),total,
              round(n*int(v['packBop'])/2**20,4),round(int(v['diskR'])/2**20,4),
              v['first95'],v['p99'],round(n*float(v['cpuUSop'])/1000,2),throttle)
    assert runs==2
