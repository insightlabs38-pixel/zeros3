from pathlib import Path
from statistics import median
import re
print('panel\tcase\tvariant\tpairs\tmedian_ms\tpaired_ratio\talloc_bytes\tallocs\tsource_bytes\tsource_calls\tpaired_min\tpaired_max')
for panel in ('bench','pair','trailerbench'):
    by={}
    for p in sorted(Path('raw').glob(panel+'-*-*.txt')):
        m=re.fullmatch(rf'{panel}-(\d+)-(.+)\.txt',p.name)
        if not m:continue
        rep,v=m.groups()
        for ln in p.read_text().splitlines():
            t=ln.split()
            if len(t)<4 or not t[0].startswith('BenchmarkMA87') or t[3]!='ns/op':continue
            k=t[0].removeprefix('BenchmarkMA87')
            vals={t[i+1]:float(t[i]) for i in range(2,len(t)-1,2)}
            by.setdefault(k,{}).setdefault(v,{})[rep]=vals
    for case,rows in sorted(by.items()):
        if 'control' not in rows:continue
        for v,values in rows.items():
            ids=sorted(values.keys()&rows['control'].keys())
            if not ids:continue
            md=lambda k:median([values[r].get(k,0) for r in ids])
            ratios=[values[r]['ns/op']/rows['control'][r]['ns/op'] for r in ids]
            ratio=median(ratios)
            print(panel,case,v,len(ids),round(md('ns/op')/1e6,4),round(ratio,3),f"{md('B/op'):.0f}",f"{md('allocs/op'):.0f}", f"{md('source-B/op'):.0f}",f"{md('calls/op'):.0f}",round(min(ratios),3),round(max(ratios),3),sep='\t')
