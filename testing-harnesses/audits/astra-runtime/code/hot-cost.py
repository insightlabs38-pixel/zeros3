"""Per-turn medians for checked hits, client + server runnable
latency samples, and aggregate mutex wait per foreground operation.
The latter is a sum of waits and can overlap other requests' service.
A sample in a bin whose lower edge is >=10ms counts as slow."""
from statistics import median
from collections import defaultdict
import sys
rows=defaultdict(list)
for line in open(sys.argv[1]):
    v=line.split()
    if v[0]=='set':
        hdr=v
    elif len(v)>4 and v[1].isdigit() and v[2]!='0':
        assert len(v)==len(hdr)
        r=dict(zip(hdr,v))
        x={k:float(val) for k,val in r.items() if k not in ('set','case')}
        x['pctSlow']=100*x['ge10ms']/x['samplesAll']
        x['pctQueued']=100*x['queued']/x['pages'] if x['pages'] else 0
        x['private']=x['bytes']-x['joined']
        rows[r['set'],r['mode']].append(x)
fields='bytes joined private packBop queuedUS pctQueued peak samplesAll ge10ms pctSlow fraction fgFinish p99 long-hist4_p99 tiny_p99'.split()
print('set mode',*fields)
for k in sorted(rows):
    b=rows[k]
    assert len(b)==6
    print(*k,*(round(median(x[c] for x in b),3) for c in fields))
