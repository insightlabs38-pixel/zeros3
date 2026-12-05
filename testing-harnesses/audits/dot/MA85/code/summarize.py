from pathlib import Path
from statistics import median
import re
print('case\tvariant\tn\tmedian_ms\tpaired_ratio\talloc_bytes\tallocs\treader_bytes\treader_calls')
for name in ('bench','layoutbench'):
    rows={}
    for p in sorted(Path('raw').glob(name+'-*-*.txt')):
        m=re.fullmatch(rf'{name}-(\d+)-(.+)\.txt',p.name)
        if not m:continue
        run,v=m.groups()
        for ln in p.read_text().splitlines():
            t=ln.split()
            if len(t)<4 or not t[0].startswith('BenchmarkMA85') or t[3]!='ns/op':continue
            values={t[i+1]:float(t[i]) for i in range(2,len(t)-1,2)}
            rows.setdefault(t[0].split('/',1)[1],{}).setdefault(v,{})[run]=values
    for case,vs in sorted(rows.items()):
        for v,r in vs.items():
            ids=sorted(r.keys()&vs.get('control',{}).keys())
            if not ids:continue
            md=lambda k:median(r[i].get(k,0) for i in ids)
            ratio=median(r[i]['ns/op']/vs['control'][i]['ns/op'] for i in ids)
            print(f"{case}\t{v}\t{len(ids)}\t{md('ns/op')/1e6:.4f}\t{ratio:.3f}\t{md('B/op'):.0f}\t{md('allocs/op'):.0f}\t{md('reader-B/op'):.0f}\t{md('reader-calls/op'):.0f}")
