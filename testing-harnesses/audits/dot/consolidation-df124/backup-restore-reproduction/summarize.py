from pathlib import Path
from statistics import median
from collections import defaultdict
import sys,re
times=defaultdict(dict); row=None; stock=0
for ln in Path(sys.argv[1]).read_text().splitlines():
    m=re.fullmatch(r'round=(\d+) arm=(\w+)',ln)
    if m:
        r,arm=m.groups()
        if arm=="stock":
            stock+=1;arm="before" if stock%2 else "after"
        row=(int(r),arm)
    m=re.search(r'BenchmarkAuditRestoreHashReuse/(copy|resume)-\d+\s+\d+\s+(\d+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',ln)
    if m:
        case,*v=m.groups();times[case][row]=tuple(map(int,v))
for case,series in times.items():
    valid=[r for r in range(1,7) if all((r,x) in series for x in ("before","after","write","replay","both"))]
    if not valid: continue
    print(case,'rounds',valid)
    baseline=[series[r,x] for r in valid for x in ('before','after')]
    med=lambda a: tuple(median(q) for q in zip(*a))
    print('stock median ns/B/allocs',med(baseline))
    for a in ['write','replay','both']:
        v=[series[r,a] for r in valid]
        wins=sum(series[r,a][0]<min(series[r,'before'][0],series[r,'after'][0]) for r in valid)
        rel=[series[r,a][0]/max(1,(series[r,'before'][0]+series[r,'after'][0])/2) for r in valid]
        print(a,med(v),'median ratio',round(median(rel),4),'strict wins',wins,'of',len(valid))
