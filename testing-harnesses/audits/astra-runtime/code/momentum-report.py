"""Do not compare borrowed BX2 capacities to CZ planned demand lengths.
Serial reuse counts full record bytes acquired, even for clipped ranges.
An abandoned full-body response can leave decoded work outstanding."""
from pathlib import Path
from collections import Counter
import sys
print('group case arm procs workers demandRuns demandB exits serialReuseB fullLoans fullLoanB chargedB readAtB calls CPUus p99')
for f in sys.argv[1:]:
    lines=Path(f).read_text().splitlines()
    assert lines.count('PASS')==8 and lines[-1].startswith('probe=after')
    counts=Counter()
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            a=v['arm'];group=v['set'];assert v['NOTRACE']=='0'
        if line.startswith('origin='):
            procs,w=int(v['procs']),int(v['workers'])
            assert (w==1)==(a=='S')
        if line.startswith('cohort='):c=v
        if not line.startswith('case='):continue
        assert c['cohort']==v['case']
        spec=v['case']
        counts[spec,a]+=1
        k,width,clients,n=spec.split('/')
        n=int(n)
        loans,planned,exits,logical,charged=[int(c[key])/n for key in 'shares capacities refused logical charged'.split()]
        if a=='BX2':
            assert planned>=logical
            vals=['-']*4+[loans,logical]
        else:
            if a!='CZ' or k!='exe' or width!='0' or clients=='1':
                assert not loans and not planned
            assert exits<=loans
            vals=[loans,planned,exits if a=='CZ' else '-',logical,'-','-']
        print(group,spec,a,procs,w,*[round(t,3) if t!='-' else t for t in vals+[charged]],v['packBop'],v['preads'],v['cpuUSop'],v['p99'])
    assert counts and set(counts.values())=={2}
    for spec,a in counts:
        assert {k for s,k in counts if s==spec}=={'CZ','CF','BX2','S'}
