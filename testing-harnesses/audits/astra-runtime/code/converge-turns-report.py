"""No deletions. Per-process warmup, then six complete permutations per case.
Record attempts include abandoned speculative work. CPU includes side clients."""
import sys,itertools
from pathlib import Path
from statistics import median
from collections import defaultdict
for fn in sys.argv[1:]:
    by=defaultdict(list)
    done=False
    side={}
    for line in Path(fn).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('diagnostic='):
            name=v['diagnostic']
        elif line.startswith('turn='):
            row=v
            assert not side
        elif line.startswith(('work ','periods=')):
            row.update(v)
        elif line.startswith('cohort='):
            assert v['cohort']==row['spec']
            row.update(v)
        elif line.startswith('matched='):
            assert v['matched']=='burst' and name!='early'
            row.update(v)
            row['sideFinish']=row['historyFinish']
        elif line.startswith('paced='):
            assert v['completed']==v['scheduled']==row['spec'].split('/')[-1]
            tag=v['paced']
            side[tag+'99']=v['p99']
            side[tag+'done']=int(v['completed'])/max(1,int(v['scheduled']))
        elif line.startswith('case='):
            assert row['spec']==v['case']
            mode=int(row['mode'])
            n=int(v['case'].split('/')[-1])
            if name!='early':
                assert len(side)==4 and float(v['wallMS'])*1000+10>=max(int(row[k]) for k in ('sideFinish','tinyFinish','fgFinish'))
            row.update(v,**side)
            side={}
            row['throttle']=int(row['throttled'])/max(1,int(row['periods']))
            row['cpus']=float(row['cpuUSop'])*n/1000/float(row['wallMS'])
            for k in ['expanded','logical','capacities','shares','groups','refused','toPipe','toSerial','between']:
                row[k]=int(row[k])/n
            assert row['refused']<=row['shares']
            cross=row['toPipe']+row['toSerial']+row['between']
            assert cross<=row['logical']+1e-5
            if mode!=1 or v['case'].startswith(('bulk/','exe/309/','exe/0/1/')):
                assert row['shares']==row['capacities']==cross==0
            row.update(probes=row['shares'],joinedBytes=row['capacities'],joins=row['refused'])
            by[v['case']].append(row)
        elif line=='PASS':
            done=True
        elif line.startswith('guestCPUs='):
            print(name,'stealPct',round(100*int(v['stealTicks'])/int(v['ticks']),2))
    assert done and by
    for spec,rows in by.items():
        assert [int(r['turn']) for r in rows]==list(range(21))
        assert [int(r['mode']) for r in rows[:3]]==[0,1,2]
        blocks=[rows[i:i+3] for i in range(3,21,3)]
        assert {tuple(int(r['mode']) for r in block) for block in blocks}==set(itertools.permutations(range(3)))
        fields='MBs cpuUSop p99 first95 expanded packBop heapBop'.split()
        if name!='early': fields+='fgFinish sideFinish tinyFinish fgDue95'.split()
        fields+=sorted(k for k in rows[0] if (k.endswith('99') and k!='p99') or k.endswith('done'))
        detail='probes joinedBytes joins toPipe logical toSerial between cpus throttle diskR'.split()
        print(name,spec,'per turn including warmup','turn mode',*fields,*detail)
        for r in rows:
            print(r['turn'],r['mode'],*[round(float(r[k]),4) for k in fields+detail])
        for a,b in [(1,0),(2,0),(2,1)]:
            for k in fields:
                vals=[]
                for block in blocks:
                    bymode={int(r['mode']):float(r[k]) for r in block}
                    if bymode[b]==0:break
                    vals.append(bymode[a]/bymode[b])
                if len(vals)==6:
                    print(name,spec,f'{a}/{b}',k,'median',round(median(vals),3),'all',*[round(x,3) for x in vals])
