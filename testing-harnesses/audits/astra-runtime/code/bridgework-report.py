"""Worker output includes pages produced by the worker itself. Only
reuse counts shared results received from another invocation. A charge
is summed over reservations, independent of the sampled peak."""
from pathlib import Path
import sys
print('set case arm workers joins/op workerMB/op reusedMB/op chargedMB/op refused/op readMB/op diskMB/op CPUms/op first95 p99 stealPct')
for f in sys.argv[1:]:
    rows=[]
    orders=[]
    origins=set()
    cells=set()
    for line in Path(f).read_text().splitlines():
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            assert v['NOTRACE']=='0'
            group=v['set']
            arm=v['arm']
            orders.append(arm)
            passed=False
        if line.startswith('origin='):
            origins.add((v['origin'],v['procs']))
            workers=int(v['workers'])
            assert (workers==1)==(arm=='S')
        if line.startswith('cohort='):c=v
        if line.startswith('case='):
            case=v['case']
            assert case==c['cohort']
            cells.add(case)
            n=int(case.split('/')[-1])
            joins,worker,reused,charge,refused=[int(c[k])/n for k in 'shares capacities logical charged refused'.split()]
            if arm=='DR':
                offered,taken=int(c['groups']),int(c['refused'])
                assert 0<=taken<=offered and (not worker or taken)
                assert not case.startswith('bulk/') or not offered
                continue
            if arm!='DQ' or case.startswith('bulk/'): assert not joins and not worker
            if worker: assert joins and charge
            rows.append([group,case,arm,workers,joins,worker/1e6,reused/1e6,charge/1e6,
                         refused,int(v['packBop'])/1e6,int(v['diskR'])/1e6/n,float(v['cpuUSop'])/1e3,v['first95'],v['p99']])
        if line=='PASS':passed=True
        if line.startswith('guestCPUs='):
            assert passed and (bool(rows)==(arm!="DR"))
            for row in rows: print(*(round(x,5) if isinstance(x,float) else x for x in row),round(100*int(v['stealTicks'])/int(v['ticks']),2))
            rows=[]
    assert not rows and len(origins)==1 and orders==orders[::-1] and len(orders)==(6 if group=='early' else 8)+2*('DR' in orders)
