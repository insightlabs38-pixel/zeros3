#!/usr/bin/env python3
"""Compare receipt identity and mirror estimates without including setup in timers."""
import re
import sys
from collections import defaultdict
from pathlib import Path
from statistics import median

def read(f):
    rows=defaultdict(list);ids={};case=None
    for l in f.read_text().splitlines():
        if "MA503 f=" in l:
            line=dict(re.findall(r"(\w+)=(\S+)",l))
            case=line['f']
            iden=(line['source'],line['wire'],line['members'],line['n'])
            assert ids.setdefault(case,iden)==iden
        elif re.match(r'^BenchmarkMA503ParquetProducer(?:-\d+)?\s+3\s',l):
            assert case is not None
            r=l.split()
            rows[case].append({r[i+1]:float(r[i]) for i in range(2,len(r),2)})
            case=None
    assert len(rows)==4 and all(len(r)==2 for r in rows.values())
    return rows,ids
p=Path(sys.argv[1])
base,expected=read(p/'base.producer.log')
print("variant\tcase\tmetric\tbase_median\tvar_median\tpair1_ratio\tpair2_ratio")
for v in ('native','alias'):
    c,ids=read(p/f'{v}.producer.log')
    assert ids==expected
    for f in sorted(base):
        for key in ('ns/op','process-cpu-ns/op','B/op','allocs/op'):
            a=[r[key] for r in base[f]];b=[r[key] for r in c[f]]
            print(v,f,key,median(a),median(b),*(round(x/y,6) for x,y in zip(b,a)),sep='\t')
