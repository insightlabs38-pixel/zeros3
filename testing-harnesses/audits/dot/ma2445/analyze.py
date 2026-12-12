import collections, csv, pathlib, sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/focus.log'
g=collections.defaultdict(dict)
for l in p.read_text().splitlines():
    if 'MA2445 row ' not in l:
        continue
    d=dict(a.split('=',1) for a in l.split('MA2445 row ',1)[1].split())
    k=d['shape'],d['stage']
    used=d['pages']=='true'
    assert used not in g[k], (d,k)
    g[k][used]=tuple(int(d[v]) for v in ('journal','page_files','page_bytes','store'))
stages='empty first duplicate replace loaded retired checkpoint maintenance reopen'.split()
w=csv.writer(sys.stdout,lineterminator='\n')
w.writerow(('shape','stage','inline_journal','paged_journal','journal_paged_minus_inline',
            'paged_page_files','paged_page_bytes','paged_journal_excluding_pages','inline_store',
            'paged_store','store_paged_minus_inline'))
assert set(g)=={(shape,stage) for shape in ('16MiB','72MiB') for stage in stages}
for shape in ('16MiB','72MiB'):
    for stage in stages:
        a,b=g[shape,stage][False],g[shape,stage][True]
        assert a[1]==a[2]==0 and b[2]<=b[0]
        w.writerow((shape,stage,a[0],b[0],b[0]-a[0],b[1],b[2],b[0]-b[2],a[3],b[3],b[3]-a[3]))
