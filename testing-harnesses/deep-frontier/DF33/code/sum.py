import json,sys,collections
rows=[json.loads(l) for f in sys.argv[1:] for l in open(f)]
by=collections.OrderedDict()
for r in rows: by.setdefault(r['family'],{})[r['variant']]=r
vs=[]
for r in rows:
    if r['variant'] not in vs: vs.append(r['variant'])
print('family'.ljust(12),''.join(v[:22].rjust(24) for v in vs))
tot=collections.Counter()
for fam,d in by.items():
    cells=[]
    for v in vs:
        r=d.get(v)
        if not r: cells.append('-'.rjust(24)); continue
        c=r['cold']; tot[v]+=c['bytes']
        dl=c['dicts'] or []
        cells.append(f"{c['bytes']:>11,} d{len(dl)//2}:{max(dl or [0])//1024}K {r['rebalance_cpu']:.1f}s".rjust(24))
    print(fam.ljust(12),''.join(cells))
print('TOTAL'.ljust(12),''.join(f"{tot[v]:>11,}".rjust(24) for v in vs))
