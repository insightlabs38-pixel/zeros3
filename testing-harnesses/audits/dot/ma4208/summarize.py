from pathlib import Path
import re,sys

def parse(path):
    rows,stores,graphs={},{},{}
    for l in Path(path).read_text().splitlines():
        if ' MA4208 ' not in l:
            continue
        s=l.split(' MA4208 ',1)[1]
        r=dict(re.findall(r'(\w+)=([\w-]+)',s))
        if s.startswith('load '):
            k=tuple(r.pop(y) for y in ('family','warm','mode','index','width'))
            assert k not in rows
            rows[k]=r
        elif s.startswith('family='):
            k=tuple(r[y] for y in ('family','warm','mode'))
            stores[k]=tuple(int(r[y]) for y in ('nodes','options','applied','zn7_options','zn7_containers','alloc','files'))
        elif s.startswith('graph '):
            k=tuple(r[y] for y in ('family','warm','mode'))
            graphs[k]=(int(r["offers"]),int(r["verified_published"]))
    assert len(rows)==192 and len(stores)==len(graphs)==16
    return rows,stores,graphs
def inspect(inp):
    rows,stores,graphs=inp
    matches=0
    for (f,h,m,i,w),a in rows.items():
        if m in ('pieces','layout'):
            assert rows[f,h,'stock',i,w]==a,(f,h,m,i,w)
            matches+=1
    assert matches==96
    for (f,h,m),a in stores.items():
        if m in ('pieces','layout'):
            assert a==stores[f,h,'stock']
            assert graphs[f,h,m]==(2,1)
    return matches
a,b=map(parse,sys.argv[1:])
assert a==b
print(f'Exact normal/race rows={len(a[0])}, actual-layout vs stock rows per lane={inspect(a)}, store layouts={len(a[1])}.')
print('16 actual-piece candidate offers, 8 selected SHA/length sequences verified in ordinary and repeated under race.')
for k,g in sorted(a[2].items()):print(*k,*g)
