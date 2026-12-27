"""Within adjacent triplets. Retain every order. Work includes HTTP,
secondary requests and their client CPU. Reference probes bracket each
process, with no correction for host interference or hidden exclusions."""
from itertools import permutations
from statistics import median
from pathlib import Path
import sys
runs=[]
r=None
for line in Path(sys.argv[1]).read_text().splitlines():
    v=dict(x.split('=',1) for x in line.split() if '=' in x)
    if line.startswith('arm='):
        assert not r and v['set']=='whole' and v['NOTRACE']=='0'
        r={'arm':v['arm']}
    if line.startswith('probe='):
        r[v['probe']]=float(v['cpuMS'])
        if v['probe']=='after':
            assert r.pop('ok') and 'rate' in r
            r['refMS']=(r['before']+r['after'])/2
            runs.append(r)
            r=None
    if line.startswith('guestCPUs='):
        r['steal']=100*int(v['stealTicks'])/int(v['ticks'])
    if line.startswith('cohort='):
        n=int(v['cohort'].split('/')[-1])
        r.update({k:int(v[k])/n for k in ('shares','logical','groups','refused','charged')})
    if line.startswith('paced='):
        tag=v['paced']
        r[tag+'99']=int(v['p99'])/1000
        r[tag+'Done']=int(v['completed'])/int(v['scheduled'])
    if line.startswith('periods='):
        r['throttle']=100*int(v['throttled'])/max(1,int(v['periods']))
    if line.startswith('case='):
        assert v['case']=='exe/0/9/87' and 'rate' not in r
        r.update(rate=float(v['MBs']),cpu=float(v['cpuUSop'])/1000,
                 cpus=n*float(v['cpuUSop'])/1e3/float(v['wallMS']),
                 first=int(v['first95'])/1000,p99=int(v['p99'])/1000,
                 pack=int(v['packBop']),alloc=int(v['heapBop']))
    if line=='PASS':
        assert r and 'ok' not in r
        r['ok']=True
assert len(runs)==18 and not r
blocks=[{x['arm']:x for x in runs[i:i+3]} for i in range(0,18,3)]
names=('BV','BX','CA') if 'CA' in blocks[0] else ('BR','BV','BX')
assert set(map(tuple,blocks))==set(permutations(names))
print('block arm rate cpuMSop activeCPUs first95MS p99MS tiny99MS history99MS tinyDone historyDone packBop allocBop sharesOp borrowedBop groupsOp refusedOp chargedBop stealPct throttledPct beforeMS afterMS')
def fmt(x):return f'{x:.5g}'
for j,r in enumerate(runs):
    print(j//3,r['arm'],*(fmt(r[k]) for k in 'rate cpu cpus first p99 tiny99 long-hist499 tinyDone long-hist4Done pack alloc shares logical groups refused charged steal throttle before after'.split()))
print('trial control field medianRatio belowOne aboveOne ratios')
for trial,control in [(names[1],names[0]),(names[2],names[0]),(names[2],names[1])]:
    for k in 'rate cpu cpus first p99 tiny99 long-hist499 pack alloc refMS'.split():
        v=[b[trial][k]/b[control][k] for b in blocks]
        print(trial,control,k,fmt(median(v)),sum(x<1 for x in v),sum(x>1 for x in v),','.join(map(fmt,v)))
