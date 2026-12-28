"""Compare adjacent warmed turns without dropping misses or rescaling times.
All hash and queue intervals are wall time, summed across clients. Process
CPU and pack reads include the side workload. Each order gets its own row."""
import sys,itertools,statistics
from pathlib import Path
def parse(path):
    rows=[]
    for line in path.read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('diagnostic='):
            group=v['diagnostic']
        elif line.startswith('order='):
            row=dict(v)
        elif line.startswith('digest '):
            row.update(v)
        elif line.startswith('paced='):
            key=v['paced']
            for field in ('scheduled','completed','p99'):
                row[key+field]=v[field]
        elif line.startswith(('periods=','matched=')):
            row.update(v)
        elif line.startswith('case='):
            assert row['spec']==v['case']
            row.update(v)
            rows.append(row)
        elif line=='PASS':
            assert len(rows)==24
        elif line.startswith('guestCPUs='):
            print(group,'stealPct',round(100*int(v['stealTicks'])/int(v['ticks']),2))
    assert len(rows)==24
    perms=set()
    chain='joined' in rows[0]
    values={1:[],2:[],3:[]}
    print('set block turn mode case rate cpuUSop p99 heapBop packBop reads diskR hitsBop concurrency busyPct waitMSop hashMSop throttlePct historyDone/Planned history99 tinyDone/Planned tiny99')
    fixed=group in ('burst','steady','balanced')
    if fixed:
        print('fixed block turn mode fgFinish historyFinish tinyFinish fgStart95 fgDue50 fgDue95 fgDue99 wallMS diskW')
    for i in range(6):
        block=rows[4*i:4*i+4]
        assert [int(r['turn']) for r in block]==list(range(4))
        assert all(int(r['order'])==i for r in block)
        assert block[0]['mode']=='1' and block[0]['case']=='exe/0/1/4'
        perms.add(tuple(r['mode'] for r in block[1:]))
        modes={int(r['mode']):r for r in block[1:]}
        assert sorted(modes)==[0,1,2]
        if chain:
            assert int(modes[1]['concurrent'])<=1
            for r in block:
                n=int(r['spec'].split('/')[-1])
                j=int(r['joined'])
                assert 0<=j<=int(r['bytes']) and (not j or r['mode']=='2')
                print('joined',group,i,r['turn'],r['mode'],j//n,'of',int(r['bytes'])//n)
        else:
            assert int(modes[0]['bytes'])==0 and int(modes[2]['concurrent'])<=1
        assert len(set(r['spec'] for r in block[1:]))==1
        for r in block:
            n=int(r['case'].split('/')[-1])
            if fixed:
                assert r['matched']==('burst' if group=='burst' else 'steady')
                assert all(n==int(r[key+f]) for key in ['long-hist4','tiny'] for f in ['scheduled','completed'])
                assert float(r['wallMS'])*1000+10>=max(int(r[k+'Finish']) for k in ('fg','history','tiny'))
                print('fixed',i,r['turn'],r['mode'],*[r[k] for k in 'fgFinish historyFinish tinyFinish fgStart95 fgDue50 fgDue95 fgDue99 wallMS diskW'.split()])
            def side(key):
                if key+'completed' not in r:
                    assert group=='foreground'
                    return ['-','-']
                return [r[key+'completed']+'/'+r[key+'scheduled'],r[key+'p99']]
            print(group,i,r['turn'],r['mode'],r['spec'],*[r[k] for k in ('MBs','cpuUSop','p99','heapBop','packBop','preads','diskR')],
                  int(r['bytes'])//n,r['concurrent'],round(100*int(r['contention'])/max(1,int(r['hits'])),2),
                  *[round(int(r[k])/1e6/n,3) for k in ('queuedNS','elapsedNS')],
                  round(100*int(r['throttled'])/max(1,int(r['periods'])),2),*side('long-hist4'),*side('tiny'))
        for k,trial,ref in ((1,1,0),(2,2,1),(3,2,0)):
            names=['MBs','cpuUSop','p99','heapBop','packBop']
            if group!='foreground':names+=['long-hist4p99','tinyp99']
            if fixed:names+=['fgFinish','historyFinish','tinyFinish','fgDue95','fgDue99','wallMS']
            values[k].append([float(modes[trial][name])/max(1,float(modes[ref][name])) for name in names])
    assert perms==set(itertools.permutations('012'))
    for k in ((1,2,3) if chain else (1,2)):
        for field,ratios in zip(names,zip(*values[k]),strict=True):
            print(group,'2/0' if k==3 else f'{k}/{k-1}',field,'median',round(statistics.median(ratios),3),'all',*(round(v,3) for v in ratios))
for fn in sys.argv[1:]:
    parse(Path(fn))
