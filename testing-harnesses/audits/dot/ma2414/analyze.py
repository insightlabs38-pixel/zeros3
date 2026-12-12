import collections,pathlib,re,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/pair-bench.log'
d=collections.defaultdict(list)
for l in p.read_text().splitlines():
    if not l.startswith('BenchmarkMA2414Clean'):continue
    a=l.split()
    m=re.fullmatch(r'BenchmarkMA2414Clean(Part|Upload)Page/([a-z-]+)/(true|false)-\d+',a[0])
    assert m,l
    fields=dict(zip(a[3::2],a[2::2],strict=True))
    d[m.group(1),m.group(2),m.group(3)].append(tuple(float(fields[k]) for k in ('ns/op','B/op','allocs/op')))
assert len(d)==24 and all(len(x)==5 for x in d.values())
print('family,shape,clean,ns,bytes,allocs,ns_over_stock,bytes_over_stock')
for key,v in sorted(d.items()):
    hist=[statistics.median(x) for x in zip(*v)]
    stock=[statistics.median(x) for x in zip(*d[key[:2]+('false',)])]
    print(*key,*(f'{x:g}' for x in hist),*(f'{x/y:.4f}' if y else 'NA' for x,y in zip(hist[:2],stock[:2])),sep=',')
