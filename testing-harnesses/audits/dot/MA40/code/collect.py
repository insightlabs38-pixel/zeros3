"""Retain each scored sample and process time as compact, lossless numeric CSV."""
import csv
from pathlib import Path
import re
import sys

raw=Path(sys.argv[1])
out=Path(sys.argv[2])
out.mkdir(exist_ok=True, parents=True)
pattern=re.compile(r'^(Benchmark\S+?)-(?P<procs>\d+)\s+(?P<iterations>\d+)\s+(?P<ns>\S+) ns/op.*?\s(?P<bytes>\d+) B/op\s+(?P<alloc>\d+) allocs/op',re.M)
with (out/'measurements.csv').open('w') as f, (out/'process.csv').open('w') as g:
    w=csv.writer(f,lineterminator='\n')
    t=csv.writer(g,lineterminator='\n')
    w.writerow(['suite','variant_pair','pair','lane','benchmark','procs','iterations','ns_per_op','B_per_op','allocs_per_op'])
    t.writerow(['variant_pair','pair','lane','user_s','system_s','elapsed_s'])
    for suite in ('ab','range','replay-scratch'):
        for p in sorted((raw/suite).glob('*.log')):
            name=p.stem.split('.')
            if suite!='ab' and not name[0].isdigit():
                continue
            v,i,x=name if suite=='ab' else (suite,*name)
            matches=pattern.findall(p.read_text())
            if not matches:
                raise RuntimeError(f'No results in {p}')
            for row in matches:
                w.writerow([suite,v,i,x,*row])
            if suite=='ab':
                t.writerow([v,i,x,*p.with_suffix('.time').read_text().strip().split(',')])
