from pathlib import Path
import collections,re,statistics,sys

p=Path(sys.argv[1]); print("candidate\tlane\tmedian_basens\tmedian_trialns\tmedian_paired_pct\tmin_pct\tmax_pct\tbase_B\tcandidate_B\tbase_allocs\tcandidate_allocs")
for f in sorted(p.glob('*.bench')):
    lanes=collections.defaultdict(dict)
    for l in f.read_text().splitlines():
        if l.startswith('TRIAL'):
            _,i,side=l.split()
        if (m:=re.match(r'^BenchmarkMA16(\S+)-\d+\s+\d+\s+(\S+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',l)):
            v=tuple(map(float,m.groups()[1:]))
            lanes[m[1]][i,side]=v
    for lane,v in lanes.items():
        pairs=[(v[str(i),'base'],v[str(i),f.stem]) for i in range(1,6)]
        control,cand=zip(*pairs)
        a=[statistics.median(x) for x in zip(*control)]
        b=[statistics.median(x) for x in zip(*cand)]
        d=[100*(y[0]/x[0]-1) for x,y in pairs]
        print('\t'.join([f.stem,lane]+[f'{z:.2f}' for z in [a[0],b[0],statistics.median(d),min(d),max(d),a[1],b[1],a[2],b[2]]]))
