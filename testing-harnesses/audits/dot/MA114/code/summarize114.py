from collections import defaultdict
from pathlib import Path
import re,statistics,sys
root=Path(sys.argv[1])
samples=defaultdict(list)
measure=re.compile(r'^BenchmarkMA114(\w+)/([^ \t]+)\s+\d+\s+([0-9.]+)\s+ns/op\s+([0-9.]+)\s+B/op\s+([0-9.]+)\s+allocs/op')
for path in sorted(root.glob('*/*.log')):
    s=path.read_text()
    if '\nPASS\n' not in s: raise ValueError(path)
    for ln in s.splitlines():
        m=measure.match(ln)
        if not m: continue
        suite,key,a,b,c=m.groups()
        key=re.sub(r'-1$','',key)
        sample,_,mode=key.partition('/')
        variant=mode or path.parent.name
        samples[suite,sample,variant].append(tuple(map(float,(a,b,c))))
print('stage\tfixture\tvariant\truns\tns_op\tmin_ns\tmax_ns\tbytes_op\tallocs_op\ttime_vs_base\tsaved_B')
for (suite,fixture,variant), rows in sorted(samples.items()):
    base=samples[suite,fixture,'stock' if suite.endswith('Ablation') else 'base']
    a,b,c=zip(*rows); med=statistics.median
    assert len(rows)==len(base)==5, (suite,fixture,variant,len(rows),len(base))
    print(f'{suite}\t{fixture}\t{variant}\t{len(rows)}\t{med(a):.1f}\t{min(a):.1f}\t{max(a):.1f}\t{med(b):.0f}\t{med(c):.0f}\t{med(a)/med([x[0] for x in base]):.3f}\t{med([x[1] for x in base])-med(b):.0f}')
