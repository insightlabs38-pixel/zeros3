"""Compare the work behind cache timings, retaining individual processes.
Aggregate counters include side clients and the current run's preceding
handler tail. An admission is not a fixed unit of bytes or a unique block.
No missing counter is silently replaced by zero."""
import re,sys
from pathlib import Path
def fields(line):
    return {k:int(v) for k,v in re.findall(r'(\w+):(\d+)',line)}
print('group arm case MBs cpuUSop heapBop p99us windowChargeB spanKept spanHits spanMisses evictions programChargeB programHits programMisses programEvictions preadPayloadB diskReadB')
for path in sys.argv[1:]:
    arm=cache=prog=rec=None
    for line in Path(path).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert not arm
            arm=v
            old={}
        if line.startswith('records='):
            rec=v
        if line.startswith('cache='):
            cache=fields(line)
            assert cache['Bytes']<=cache['Budget'] and not cache['Corrupt']
        if line.startswith('programs='):
            prog=fields(line)
            assert prog['Bytes']<=prog['Budget']
        if line.startswith('case='):
            assert arm and cache and prog
            delta=[]
            for scope,m,keys in [('win',cache,['SpanKept','SpanHits','SpanMisses','Evictions']),
                                  ('xd',prog,['Hits','Misses','Evictions'])]:
                delta.append(m['Bytes'])
                for k in keys:
                    value=m[k]-old.get((scope,k),0)
                    assert value>=0
                    delta.append(value)
                    old[scope,k]=m[k]
            print(arm['set'],arm['arm'],v['case'],v['MBs'],v['cpuUSop'],v['heapBop'],v['p99'],
                  *delta,rec['storedB'] if rec else '-',v['diskR'])
            cache=prog=rec=None
        if line=='PASS':
            assert arm and not cache and not prog
            arm=None
    assert not arm
