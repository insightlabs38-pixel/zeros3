import collections, re, statistics, sys
rows = collections.defaultdict(list)
pattern = re.compile(r"BenchmarkLR186/(\d+)/(\d+)/(\w+)-\d+\s+\d+\s+(\d+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op")
for line in open(sys.argv[1]):
    m = pattern.match(line)
    if m:
        n, basis, arm, *values = m.groups()
        rows[int(n), int(basis), arm].append(tuple(map(int, values)))
assert len(rows) == 84, len(rows)
print("ordinals\tpositive_basis_points\tarm\tsamples\tns_op\tbytes_op\tallocs_op")
for key, samples in sorted(rows.items()):
    assert len(samples) == 3
    print(*key, len(samples), *(statistics.median(c) for c in zip(*samples)), sep="\t")
