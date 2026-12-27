"""Compare demand schedules on an identical diagnostic binary. All byte
figures are per completed primary request. No competing side traffic.
Loan and lowering counters overlap. Neither counts device bytes."""
import sys
from pathlib import Path
fields="visits changes front ahead reuse resizes bytesB checkoutB slackB freshB clearsB shortfall lower wire pinDemand".split()
print("group case schedule",*fields)
for file in sys.argv[1:]:
    path=Path(file)
    lines=path.read_text().splitlines()
    assert lines.count('PASS')==1
    group=path.stem.split('-')[1]
    policy=path.stem.split('-')[2]
    t=s=None
    seen=False
    for line in lines:
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('tile='):
            assert not t and v['policy']==policy
            case=v.pop('tile')
            v.pop('policy')
            t={k:int(n) for k,n in v.items()}
            assert t['changes']<=t['visits'] and (policy!='BR' or t['changes']==0)
            assert t['front']+t['ahead']==t['resizes']+t['reuse']<=t['fills']
            assert t['forwardB']+t['spareB']<=t['bytesB']
            seen|=bool(t['visits'])
        if line.startswith('shape='):
            assert t and not s and case==v.pop('shape')
            s={k:int(n) for k,n in v.items()}
        if line.startswith('case='):
            assert t and s and case==v['case']
            n=int(case.split('/')[-1])
            print(group,case,policy,*(format((t|s)[k]/n,'.2f') for k in fields))
            t=s=None
    assert not t and not s
    if group=='source':assert seen
