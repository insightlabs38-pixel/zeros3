import collections, re, statistics, sys
p = re.compile(r"BenchmarkMA345DigestBoundary/(\d+/\d+/\w+)(?:-\d+)?\s+\d+\s+(\d+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op")
print("file\tpanel\tsamples\tns_op\tbytes_op\tallocs_op")
for path in sys.argv[1:]:
    rows = collections.defaultdict(list)
    for line in open(path):
        m = p.match(line)
        if m:
            k, *values = m.groups()
            rows[k].append(tuple(map(int, values)))
    for k, v in sorted(rows.items()):
        assert len(v) == 5
        print(path.split("/")[-1], k, len(v), *(statistics.median(c) for c in zip(*v)), sep="\t")
