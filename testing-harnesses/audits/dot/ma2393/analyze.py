import collections, pathlib, statistics
r=collections.defaultdict(dict)
lines=(pathlib.Path(__file__).parent/'raw/native.log').read_text().splitlines()
for line in lines:
    if 'MA2393 row ' not in line: continue
    x=dict(v.split('=',1) for v in line.split('MA2393 row ',1)[1].split())
    group=r[x['family'],int(x['mode'])]
    rep=int(x['rep']);assert rep not in group
    group[rep]=x
assert len(r)==8 and all(set(g)=={0,1,2} for g in r.values())
def med(g,k):return int(statistics.median(int(x[k]) for x in g.values()))
print('family,slots,anchors,stock_alloc,packed_alloc,stock_ns,packed_ns')
for name in sorted({g[0] for g in r}):
    a,b=r[name,0],r[name,1]
    assert all(a[i][k]==b[i][k] for i in a for k in ('table','anchors','packedEligible'))
    print(name,med(a,'table'),med(a,'anchors'),med(a,'alloc'),med(b,'alloc'),med(a,'ns'),med(b,'ns'),sep=',')
