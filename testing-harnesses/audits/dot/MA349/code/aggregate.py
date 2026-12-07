import collections,re,statistics,sys
print("file\tpanel\tsamples\tns_op\tbytes_op\tallocs_op")
for path in sys.argv[1:]:
    rows=collections.defaultdict(list)
    for l in open(path):
        m=re.match(r"BenchmarkMA349(\w+(?:/\S+?)?)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
        if m:rows[m[1]].append(tuple(map(float,m.groups()[1:])))
    for k,v in sorted(rows.items()):
        assert len(v)==(6 if "confirm" in path else 4)
        print(path.rsplit("/",1)[-1],k,len(v),*(statistics.median(c) for c in zip(*v)),sep="\t")
