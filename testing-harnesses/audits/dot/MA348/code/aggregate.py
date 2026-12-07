import collections,re,statistics,sys
print("file\tpanel\tsamples\tns_op\tbytes_op\tallocs_op")
for path in sys.argv[1:]:
    rows=collections.defaultdict(list)
    for line in open(path):
        m=re.match(r"Benchmark(MA34\S+?/\S+?)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
        if m:
            key,*v=m.groups()
            rows[key].append(tuple(map(float,v)))
    for k,v in sorted(rows.items()):
        assert len(v)==(6 if 'paired' in path else 5)
        print(path.rsplit("/",1)[-1],k,len(v),*(statistics.median(c) for c in zip(*v)),sep="\t")
