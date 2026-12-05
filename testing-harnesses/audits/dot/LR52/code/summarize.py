from pathlib import Path
from statistics import median
from collections import defaultdict
import re
panels=defaultdict(lambda:defaultdict(dict))
for p in sorted(Path('raw').glob('*.txt')):
    m=re.fullmatch(r'(bench|isolate|tailbench|dirbench)-(\d+)(?:-(.*))?\.txt',p.name)
    if not m:continue
    panel,trial,variant=m.groups()
    for row in p.read_text().splitlines():
        t=row.split()
        if len(t)<4 or not t[0].startswith('BenchmarkLR52') or t[3]!='ns/op': continue
        values={t[i+1]:float(t[i]) for i in range(2,len(t)-1,2)}
        case=t[0].replace('BenchmarkLR52','')
        v=variant
        if panel=='tailbench':
            case,v=case.rsplit('/',1)
        if panel=='dirbench':
            case,v=case.split('/',2)[1:]
        panels[(panel,case)][v][int(trial)]=values
print('panel\tcase\tvariant\treps\tmedian_ns\tmin_ns\tmax_ns\tpaired_ratio\talloc_B\tallocs\tsource_B\tcalls\tdirectory_B')
for (panel,case),variants in sorted(panels.items()):
    for v,rep in sorted(variants.items()):
        md=lambda k:median([x.get(k,0) for x in rep.values()])
        obs=[x['ns/op'] for x in rep.values()]
        base=variants.get('control',variants.get('suffix-0',variants.get('native-find',{})))
        pairs=sorted(rep.keys()&base.keys())
        speed=median([rep[i]['ns/op']/base[i]['ns/op'] for i in pairs]) if pairs and not v.endswith('/verify') else 0
        print(panel,case,v,len(obs),round(md('ns/op'),1),min(obs),max(obs),round(speed,3),int(md('B/op')),int(md('allocs/op')),int(md('src-B/op')),md('calls/op'),int(md('directory-B')),sep='\t')
