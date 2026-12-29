"""All orders retained. Seek wire is actual full frame input on the
attempt, not device reads. FullDecoded includes the literal op prefix."""
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
for path in sys.argv[1:]:
    groups=defaultdict(list)
    passed=False
    for line in Path(path).read_text().splitlines():
        v=dict(item.split('=',1) for item in line.split() if '=' in item)
        if line.startswith('diagnostic='):
            name=v['diagnostic']
        elif line.startswith('turn='):
            row=v
        elif line.startswith(('work ','periods=')):
            row.update(v)
        elif line.startswith('paced='):
            row[v['paced']+'99']=v['p99']
            row[v['paced']+'fraction']=int(v['completed'])/max(1,int(v['scheduled']))
        elif line.startswith('case='):
            row.update(v)
            assert row['spec']==v['case']
            n=int(v['case'].split('/')[-1])
            for k in 'lowered fullWire fullDecoded savedIndex seekWire sought returned expanded failed carried carryCharge passed fullBusy launches joinedSeek joinedFull waited waitNS'.split():
                row[k]=int(row[k])/n
            row['materialized']=row['fullDecoded']+row['expanded']
            row['wire']=row['fullWire']+row['seekWire']-row['joinedSeek']-row['joinedFull']
            assert row['wire']>=0 and row['failed']==0
            row['throttle']=int(row['throttled'])/max(1,int(row['periods']))
            assert row['returned']<=row['expanded']
            assert row['mode']!='0' or row['joinedSeek']==row['joinedFull']==row['launches']==0
            assert row['carried']<=row['carryCharge'] and row['carried']<=row['returned']
            groups[v['case']].append(row)
        elif line=='PASS':
            passed=True
        elif line.startswith('guestCPUs='):
            print(name,'stealPct',round(int(v['stealTicks'])*100/int(v['ticks']),2))
    assert passed and len(groups)==2
    for case,rows in groups.items():
        assert [int(r['turn']) for r in rows]==list(range(14))
        assert ''.join(r['mode'] for r in rows)=='01011010010110'
        fields='MBs cpuUSop first95 p99 heapBop materialized wire'.split()
        if 'tiny99' in rows[0]:fields+=['tiny99','medium99','tinyfraction','mediumfraction']
        detail='fullDecoded expanded sought returned savedIndex kept total seekWire failed carried carryCharge passed fullBusy launches joinedSeek joinedFull waited waitNS throttle diskR diskW'.split()
        print(name,case,'turn mode',*fields,*detail)
        for row in rows:
            print(name,case,row['turn'],row['mode'],*[round(float(row[k]),3) for k in fields+detail])
        for k in fields:
            ratios=[]
            for i in range(2,14,2):
                base,trial=sorted(rows[i:i+2],key=lambda r:r['mode'])
                if float(base[k])==0:break
                ratios.append(float(trial[k])/float(base[k]))
            if len(ratios)==6:
                print(name,case,k,'median',round(median(ratios),3),'ratios',*[round(x,3) for x in ratios])
