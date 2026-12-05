from pathlib import Path
from statistics import median
import re
vals={}
for f in sorted(Path('raw').glob('runtime-fixed-*.txt')):
    m=re.fullmatch(r'runtime-fixed-(\d+)\.txt',f.name)
    for ln in f.read_text().splitlines():
        t=ln.split()
        if len(t)<4 or t[3]!='ns/op' or not t[0].startswith('BenchmarkLR51'):continue
        row=t[0].split('/')
        if len(row)==4:
            _,case,mode,n=row
        elif len(row)==2:
            _,mode=row;case,n='encode','65534'
        else:continue
        values={t[i+1]:float(t[i]) for i in range(2,len(t)-1,2)}
        vals.setdefault((case,n),{}).setdefault(mode,{})[m[1]]=values
print('case\trequest\tmode\tn\tmedian_ns\tpaired_ratio\tmedian_source_B\tframes\twire_B\talloc_B')
for (case,n),a in sorted(vals.items()):
    if 'bytes' not in a:continue
    for v,s in a.items():
        ids=sorted(s.keys()&a['bytes'].keys())
        if not ids:continue
        key='ns/op' if case=='encode' else 'ns/request'
        if any(key not in s[j] or key not in a['bytes'][j] for j in ids):continue
        md=lambda k:median(s[j].get(k,0) for j in ids)
        ratio=median(s[j][key]/a['bytes'][j][key] for j in ids)
        print(case,n,v,len(ids),round(md(key)),round(ratio,3),round(md('source-B/request')),round(md('frames/request'),3),round(md('file-B')),round(md('alloc-B')),sep='\t')
