import collections, pathlib, re, statistics, sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/bench.log'
data=collections.defaultdict(list)
for line in p.read_text().splitlines():
    if not line.startswith('BenchmarkMA2400Partition/'): continue
    a=line.split()
    m=re.fullmatch(r'BenchmarkMA2400Partition/([a-z]+)/([012])-\d+',a[0])
    assert m,line
    fields=dict(zip(a[3::2],a[2::2],strict=True))
    data[m.group(1),int(m.group(2))].append(tuple(float(fields[k]) for k in ('parts','ns/op','B/op','allocs/op')))
assert len(data)==12 and all(len(v)==5 for v in data.values())
print('lane,mode,parts,ns,bytes,allocs,ns_over_stock,bytes_over_stock,allocs_over_stock')
for lane in ('independent','grouped','giant','cross'):
    med=[tuple(statistics.median(x) for x in zip(*data[lane,m])) for m in range(3)]
    assert len({int(v[0]) for v in med})==1
    for mode,v in enumerate(med):
        rat=tuple(a/b if b else 1 for a,b in zip(v[1:],med[0][1:]))
        print(lane,mode,*(int(x) for x in v),*(f'{x:.5f}' for x in rat),sep=',')
