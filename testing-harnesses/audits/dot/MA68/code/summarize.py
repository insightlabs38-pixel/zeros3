from collections import defaultdict
from pathlib import Path
import csv,re,statistics,sys
root=Path(sys.argv[1])
name=sys.argv[2]
w=csv.writer(sys.stdout)
med=statistics.median
if name in {'append','seal','reuse'}:
    stats=defaultdict(dict)
    for f in root.glob(f'{name}-*-*.txt'):
        _,n,v=f.stem.split('-')
        for line in f.read_text().splitlines():
            x=line.split()
            if not x or not x[0].startswith('BenchmarkMA68'):continue
            for value,unit in zip(x[2::2],x[3::2]):
                stats[x[0],unit][int(n),v]=float(value)
    w.writerow(['bench','unit','pairs','stock_median','candidate_median','median_candidate_stock','min_ratio','max_ratio'])
    for (case,unit),values in sorted(stats.items()):
        n=sorted(i for i,v in values if v=='stock' and (i,name) in values)
        a=[values[i,'stock'] for i in n]; b=[values[i,name] for i in n]
        if not n:continue
        c=[y/x for x,y in zip(a,b) if x]
        w.writerow([case,unit,len(n),med(a),med(b),med(c) if c else '',min(c) if c else '',max(c) if c else ''])
elif name=='native':
    stats=defaultdict(dict)
    digests=defaultdict(dict)
    for f in root.glob('pair-*-*.txt'):
        _,n,v=f.stem.split('-')
        contexts=''
        for line in f.read_text().splitlines():
            if line.startswith('=== RUN') and re.search(r'TestMA68[A-Za-z/0-9]+$',line):
                contexts=line.split()[-1].split('TestMA68')[1]
            d=re.findall(r'([A-Za-z_0-9]+)=(-?\d+)',line)
            for k,x in d:
                if 'fingerprint' in k:continue
                stats[contexts,k][int(n),v]=int(x)
            fp=re.search(r'record_fingerprint=([0-9a-f]{64})$',line)
            if fp:digests[contexts][int(n),v]=fp.group(1)
    for ctx, ds in digests.items():
        assert len(set(ds.values()))==1,(ctx,ds)
    w.writerow(['case','metric','pairs','stock_median','candidate_median','stock_min','stock_max','candidate_min','candidate_max'])
    for (case,metric), vals in sorted(stats.items()):
        n=sorted(i for i,v in vals if v=='stock' and (i,'combined') in vals)
        a=[vals[i,'stock'] for i in n]; b=[vals[i,'combined'] for i in n]
        if not n:continue
        w.writerow([case,metric,len(n),med(a),med(b),min(a),max(a),min(b),max(b)])
