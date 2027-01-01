"""Keep all six permutations. Contrast EI with the mean of both CF
processes inside a block and print the independent control spread.
The two CPU profile pairs get no throughput weight."""
from pathlib import Path
from statistics import median
from itertools import permutations
import sys
def fields(line):
    return dict(k.split('=',1) for k in line.split() if '=' in k)
def frames(path):
    a=None
    for line in Path(path).read_text().splitlines():
        if line.startswith('arm='):
            if a:
                assert a['pass'] and a['after']
                yield a
            a=dict(arm=fields(line)['arm'],cases={},shape=[],flat={},after=False)
        if line.startswith(('origin=','pack raw=')):a['shape'].append(line)
        if line.startswith('case='):
            v=fields(line)
            assert v['case'] not in a['cases']
            a['cases'][v.pop('case')]=v
        if line=='PASS':a['pass']=True
        if line.startswith('probe=after'):a['after']=True
        if line.endswith((' zeros3.scCopy',' zeros3.scStreams',' zeros3.scRepeats')):
            w=line.split()
            assert w[0].endswith('ms')
            a['flat'][w[-1]]=float(w[0][:-2])
    assert a['pass'] and a['after']
    yield a
v=list(frames(sys.argv[1]))
assert len(v)==18 and all(a['shape']==v[0]['shape'] and len(a['cases'])==3 for a in v)
blocks=[v[j:j+3] for j in range(0,18,3)]
assert {tuple(a['arm'] for a in b) for b in blocks}==set(permutations(('CF','A','EI')))
print('case metric trialMedian vsControlRange higher trialFirst trialLast allRatios ctrlRatios')
for cell in v[0]['cases']:
    for name in ['cpuUSop','MBs','first95','p99','heapBop','packBop','preads']:
        aa=[];ratios=[];first=[];last=[]
        for b in blocks:
            x,y,z=[float(a['cases'][cell][name]) for a in sorted(b,key=lambda a:a['arm'])]
            assert min(x,y)>0
            r=2*z/(x+y)
            ratios.append(r);aa.append(x/y)
            if b[0]['arm']=='EI':first.append(r)
            if b[-1]['arm']=='EI':last.append(r)
        def show(values):return ','.join(f'{q:.4f}' for q in values)
        print(cell,name,round(median(ratios),4),show([min(aa),max(aa)]),sum(q>1 for q in ratios),show([median(first),median(last)]),show(ratios),show(aa))
p=list(frames(sys.argv[2]))
assert [a['arm'] for a in p]==['CF','EI','EI','CF']
for a in p:
    c=a['cases']['exe/0/1/111']
    print('profile',a['arm'],c['cpuUSop'],*(k+'USop='+str(round(a['flat'][k]*1000/111,2)) for k in ['zeros3.scCopy','zeros3.scStreams','zeros3.scRepeats']))
