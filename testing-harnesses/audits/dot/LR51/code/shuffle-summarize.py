from pathlib import Path
from statistics import median
import re
rows={}
for p in sorted(Path('raw').glob('shuffle-bench-*-*.txt')):
    m=re.fullmatch(r'shuffle-bench-(\d+)-(native|unroll|swar)\.txt',p.name)
    if not m:continue
    run,mode=m.groups()
    for ln in p.read_text().splitlines():
        t=ln.split()
        if len(t)<4 or not t[0].startswith('BenchmarkLR51Shuffle/') or t[3]!='ns/op':continue
        rows.setdefault(t[0].split('/',1)[1],{}).setdefault(mode,{})[run]=float(t[2])
print('case\tvariant\tpairs\tmedian_ns\tpaired_ratio')
for case,by in sorted(rows.items()):
    for v,rv in by.items():
        ks=rv.keys()&by['native'].keys()
        if not ks:continue
        print(case,v,len(ks),round(median(rv[k] for k in ks)),round(median(rv[k]/by['native'][k] for k in ks),3),sep='\t')
