"""Compare the two policies to both copies of the control in each
position-balanced group. Keep order effects visible. No profile timing
in the rate comparison. CPU samples are inclusive except for scCopy."""
from pathlib import Path
from statistics import median
import sys
def parse(path):
    measurements=[]
    shapes=set()
    arm=None
    for line in Path(path).read_text().splitlines():
        f=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            assert arm is None
            arm=f['arm']
            group=f['set']
            cells={}
            passed=False
        if line.startswith(('origin=','pack raw=')):shapes.add(line)
        if line.startswith('probe=before'):before=float(f['cpuMS'])
        if line.startswith('periods='):throttle=int(f['throttledUS'])
        if line.startswith('case='):
            spec=f.pop('case')
            n=int(spec.split('/')[-1])
            assert spec not in cells
            cells[spec]={k:float(v) for k,v in f.items()}
            cells[spec]['throttle']=throttle/n
        if line=='PASS':passed=True
        if line.startswith('guestCPUs='):steal=100*int(f['stealTicks'])/int(f['ticks'])
        if line.startswith('probe=after'):
            assert passed and len(cells)==2
            for c in cells.values():c.update(probe=(before+float(f['cpuMS']))/2,steal=steal)
            measurements.append((arm,cells))
            arm=None
    assert arm is None and len(shapes)==2
    return group,measurements

# Loopbuf uses EP+A duplicates and no profile input.
ring=sys.argv[1]=='--loopbuf'
labels=('EU','CF','EP') if ring else ('EP','EF','CF')
trial,other,base=labels
print('group case metric ratio median lower first last rows')
for path in (sys.argv[2:] if ring else sys.argv[1:-1]):
    group,seq=parse(path)
    blocks=[dict(seq[i:i+4]) for i in range(0,len(seq),4)]
    assert len(blocks)==(4 if group=='full' or (not ring and group=='disconnect') else 2)
    assert all(set(b)==set(labels)|{'A'} for b in blocks)
    if len(blocks)==4:
        assert all({list(b)[k] for b in blocks}==set(blocks[0]) for k in range(4))
    for spec in blocks[0]['CF']:
        for metric in ('MBs','cpuUSop','first95','p99','heapBop','packBop','probe','steal','throttle'):
            for t,c in [(trial,base+'+A'),(other,base+'+A'),(trial,other),('A',base)]:
                def avg(b):return sum(b[j][spec][metric] for j in c.split('+'))/len(c.split('+'))
                if any(avg(b)==0 for b in blocks):continue
                v=[b[t][spec][metric]/avg(b) for b in blocks]
                def order(before):
                    q=[val for val,b in zip(v,blocks) if (list(b).index(t)<list(b).index(c.split('+')[0]))==before]
                    return round(median(q),3) if q else '-'
                print(group,spec,metric,t+'/'+c,round(median(v),3),sum(x<1 for x in v),order(True),order(False),','.join(f'{x:.3f}' for x in v))
if ring:sys.exit(0)
def milliseconds(value):
    if value=='0':return 0
    if value.endswith('ms'):return float(value[:-2])
    assert value.endswith('s')
    return 1000*float(value[:-1])
count=0
for line in Path(sys.argv[-1]).read_text().splitlines():
    w=line.split()
    if line.startswith('arm='):name=w[0].split('=')[1];cost={}
    if line.startswith('case='):n=int(w[0].split('/')[-1])
    if len(w)>=6 and w[4].endswith('%'):
        for k in ['scCopy','decodePackPayloadD','(*packRunReader).record','(*pipeReader).run','(*manifestReader).serialRecord']:
            if w[5]=='zeros3.'+k:
                cost[k]=round(milliseconds(w[0] if k=='scCopy' else w[3])/n,3)
    if line.startswith('profiled='):
        count+=1
        print('profile',name,'ms/op',cost)
assert count==8
