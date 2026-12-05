from pathlib import Path
from statistics import median
import re
def panel(kind):
    rows={}
    for f in sorted(Path('raw').glob(kind+'-bench-*.txt')):
        m=re.fullmatch(rf'{kind}-bench-(\d+)-(.+)\.txt',f.name)
        if not m: continue
        run, mode=m.groups()
        for ln in f.read_text().splitlines():
            t=ln.split()
            if not t or not t[0].startswith('BenchmarkMA84'): continue
            k=t[0].split('/',1)[1]
            if len(t)<4 or t[3]!="ns/op": continue
            vals={t[i+1]:float(t[i]) for i in range(2,len(t)-1,2)}
            rows.setdefault(k,{}).setdefault(mode,{})[run]=vals
    print("panel\tcase\tvariant\tpairs\tmedian_ms\tpaired_relative_median\tread_bytes\tread_calls\tB/op\tallocs/op")
    for k,by in sorted(rows.items()):
        for mode,s in by.items():
            ids=sorted(s.keys()&by.get("control",{}).keys())
            if not ids: continue
            md=lambda key:median([s[z].get(key,0) for z in ids])
            ratio=median(s[z]["ns/op"]/by["control"][z]["ns/op"] for z in ids)
            print(f"{kind}\t{k}\t{mode}\t{len(ids)}\t{md('ns/op')/1e6:.4f}\t{ratio:.3f}\t{md('read-B/op'):.0f}\t{md('reads/op'):.0f}\t{md('B/op'):.0f}\t{md('allocs/op'):.0f}")
panel('model')
panel('parity')
