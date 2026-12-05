"""Summarize independent, alternated A/B processes. Negative changes are improvements."""
import csv
import pathlib
import re
import statistics
import sys

raw=pathlib.Path(sys.argv[1])
out=pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
line=re.compile(r'^(Benchmark\S+?)-\d+\s+\d+\s+(\S+) ns/op.*?\s(\d+) B/op\s+(\d+) allocs/op',re.M)
def parse(p):
    a={n: tuple(map(float, v)) for n,*v in line.findall(p.read_text())}
    if not a:
        raise RuntimeError(f"Empty benchmark log: {p}")
    return a
def med(x):
    return statistics.median(x)
def cpu(p):
    return sum(map(float,p.read_text().split(',')[:2]))
def rows(group):
    for v in group:
        if v in ('range','replay-scratch'):
            path=raw/v
            pair=lambda i,k:path/f'{i}.{k}.log'
            base='stock'
        else:
            path=raw/'ab'
            pair=lambda i,k:path/f'{v}.{i}.{k}.log'
            base='eager' if v=='compact' else 'stock'
        both=[]
        for i in range(1,6):
            a,b=parse(pair(i,base)),parse(pair(i,v))
            assert a.keys()==b.keys(),(v,i)
            both.append((a,b))
        for case in sorted(both[0][0]):
            a,b=([a[case] for a,_ in both],[b[case] for _,b in both])
            for k,metric in enumerate(('ns/op','B/op','allocs/op')):
                av,bv=[x[k] for x in a],[x[k] for x in b]
                ratios=[100*(y/x-1) for x,y in zip(av,bv) if x]
                yield v,base,case,metric,med(av),med(bv),round(med(ratios),4),round(min(ratios),4),round(max(ratios),4),sum(r<0 for r in ratios)
        if v not in ('range','replay-scratch'):
            a,b=([cpu(pair(i,base).with_suffix('.time')) for i in range(1,6)],[cpu(pair(i,v).with_suffix('.time')) for i in range(1,6)])
            q=[100*(y/x-1) for x,y in zip(a,b)]
            yield v,base,'fixed native parse and replay','CPU seconds',med(a),med(b),round(med(q),4),round(min(q),4),round(max(q),4),sum(r<0 for r in q)
with (out/'summary.csv').open('w') as f:
    w=csv.writer(f, lineterminator="\n")
    w.writerow(['variant','baseline','case','metric','stock_median','candidate_median','paired_change_pct','min_pct','max_pct','pairs_improved'])
    w.writerows(rows(sys.argv[3:] or ['eager','compact','seq','writer','known','combined','range']))
