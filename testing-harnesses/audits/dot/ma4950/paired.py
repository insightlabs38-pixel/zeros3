from pathlib import Path
import statistics
import sys
stage=Path(sys.argv[1])
print("| Lane | Shape | Members | Objects picked | Stat probes stock/bound | Allocated MB stock/bound | CPU ms stock/bound | Wall ms stock/bound | Wins alloc/CPU/wall |\n|---|---|---:|---:|---:|---:|---:|---:|---:|")
for lane in ('owner-focus','owner-race'):
    txt=(stage/'raw'/f'{lane}.log').read_text()
    rounds={}
    for line in txt.splitlines():
        tag='MA4950 shape='
        if tag not in line:continue
        d=dict(x.split('=') for x in line[line.index(tag)+7:].split())
        shape=d.pop('shape')
        d={k:int(v) for k,v in d.items()}
        group=rounds.setdefault(shape,{})
        name=d['r'],d['arm']
        assert name not in group
        group[name]=d
    assert set(rounds)=={'alllive','short','grouped','singleton'}
    for shape,g in rounds.items():
        assert len(g)==18 and len({(x['members'],x['selected']) for x in g.values()})==1
        control=[g[r,a] for r in range(6) for a in [0,2]]
        bound=[g[r,1] for r in range(6)]
        f=lambda xs,k:statistics.median(x[k] for x in xs)
        pair=lambda k,n:f'{f(control,k)/n:.3f}/{f(bound,k)/n:.3f}'
        wins=[sum(g[r,1][s]<min(g[r,0][s],g[r,2][s]) for r in range(6)) for s in ('alloc','cpu_ns','ns')]
        seq='/'.join(f'{w} of 6' for w in wins)
        print(f"| {lane} | {shape} | {bound[0]['members']} | {bound[0]['selected']} | {int(f(control,'stats'))}/{int(f(bound,'stats'))} | {pair('alloc',1e6)} | {pair('cpu_ns',1e6)} | {pair('ns',1e6)} | {seq} |")
