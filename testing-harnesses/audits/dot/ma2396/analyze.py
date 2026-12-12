import collections, pathlib, re, statistics
rows=collections.defaultdict(list)
for l in (pathlib.Path(__file__).parent/'raw/bench.log').read_text().splitlines():
    if not l.startswith('BenchmarkMA2396Writer/'): continue
    m=re.fullmatch(r'BenchmarkMA2396Writer/(\d+)/(\d+)-\d+\s+\d+\s+(\d+) ns/op\s+[\d.]+ MB/s\s+(\d+) B/op\s+(\d+) allocs/op',l)
    assert m,l
    u,i,n,b,a=map(int,m.groups())
    rows[u,i].append((n,b,a))
assert len(rows)==15 and all(len(x)==5 for x in rows.values())
print('unit,mode,ns_per_op,bytes_per_op,allocs_per_op')
for k,v in sorted(rows.items()):
    print(*k,*(int(statistics.median(x)) for x in zip(*v)),sep=',')
