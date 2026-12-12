import collections,pathlib,re,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/bench.log'
data=collections.defaultdict(list)
for line in p.read_text().splitlines():
    if not line.startswith('BenchmarkMA2413MultipartETag/'):continue
    a=line.split()
    m=re.fullmatch(r'BenchmarkMA2413MultipartETag/(\d+)/([012])-\d+',a[0])
    assert m,line
    metrics=dict(zip(a[3::2],a[2::2],strict=True))
    data[int(m.group(1)),int(m.group(2))].append(tuple(float(metrics[k]) for k in ('ns/op','B/op','allocs/op')))
assert set(data)=={(size,m) for size in (1,16,512,10000) for m in range(3)}
assert all(len(x)==5 for x in data.values())
print('parts,mode,ns,bytes,allocs,ns_over_stock,bytes_over_stock')
for size in (1,16,512,10000):
    med=[tuple(statistics.median(x) for x in zip(*data[size,m])) for m in range(3)]
    for mode,v in enumerate(med):
        print(size,mode,*(f'{n:g}' for n in v),*(f'{n/b:.4f}' if b else 'NA' for n,b in zip(v[:2],med[0][:2])),sep=',')
