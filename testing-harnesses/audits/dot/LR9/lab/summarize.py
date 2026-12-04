import collections, csv, statistics, sys
from pathlib import Path
rows = collections.defaultdict(dict)
for name in sys.argv[1:]:
    assert Path(name).read_text().splitlines()[-1]=='PASS',name
    for r in csv.reader(Path(name).open()):
        if not r or r[0]!='LR9': continue
        _,family,medium,zipped,workers,rep,mode,n,w,wall,prep,wait,physical,sha=r
        key=(workers,family,medium,zipped)
        sub=(int(rep),int(mode))
        assert sub not in rows[key], (key, sub)
        rows[key][sub]=(int(wall),int(prep),int(wait),int(n),int(w),int(physical),sha)
print('workers\tfamily\tmedium\tcompressed\tmode\trepeats\trows\twindows\tstage_base_ms\tprep_base_ms\twait_base_ms\tstage_change_pct\tprep_change_pct\twait_change_pct\tprep_wins\tsha256')
for key,pairs in rows.items():
    n=len(pairs)//4
    assert n*4==len(pairs) and len({q[3:] for q in pairs.values()})==1,key
    control=[pairs[i,0] for i in range(n)]
    for mode in range(1,4):
        variant=[pairs[i,mode] for i in range(n)]
        med=[f'{statistics.median(x[i] for x in control)/1e6:.3f}' for i in range(3)]
        pct=[f'{100*statistics.median(y[i]/x[i]-1 for x,y in zip(control,variant)):+.2f}' for i in range(3)]
        print(*key,mode,n,*control[0][3:5],*med,*pct,sum(y[1]<x[1] for x,y in zip(control,variant)),control[0][-1],sep='\t')
