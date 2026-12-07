from pathlib import Path
from statistics import median
from collections import defaultdict
import re, sys
p = Path(sys.argv[1])
data={}
ids={}
for label in ('base','smaller','alias'):
    d={};m={}
    for line in (p/f'{label}.bench.log').read_text().splitlines():
        if line.startswith("MA508 round="):
            r=dict(re.findall(r"(\w+)=(\S+)",line));key=(r["case"],int(r["round"]))
        if 'MA503 f=' in line:
            r=dict(re.findall(r"(\w+)=(\S+)",line))
            x=tuple(r[k] for k in ('source','wire','members','n'))
            assert m.setdefault(key,x)==x
        if re.match(r'^BenchmarkMA503ParquetProducer(?:-\d+)?\s+3\s',line):
            f=line.split()
            d[key]={f[j+1]:float(f[j]) for j in range(2,len(f),2)}
    assert len(d)==8 and d.keys()==m.keys()
    data[label]=d;ids[label]=m
assert ids['base']==ids['smaller']==ids['alias']
print('variant\tcase\tmetric\tpaired_delta_pct_1\tpaired_delta_pct_2\tpaired_delta_pct_3\tpaired_delta_pct_4\tmedian_delta_pct')
for label in ('smaller','alias'):
    for name in sorted({n for n,i in data['base']}):
        for key in ('process-cpu-ns/op','ns/op','B/op','allocs/op'):
            d=[(data[label][name,j][key]/data['base'][name,j][key]-1)*100 for j in range(1,5)]
            print(label,name,key,*(round(x,3) for x in (*d,median(d))),sep="\t")
