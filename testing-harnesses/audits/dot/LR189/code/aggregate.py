import collections,re,statistics,sys
print("file\tpanel\tsamples\tns_op\tbytes_op\tallocs_op\tstored_B_if_reported")
for path in sys.argv[1:]:
    rows=collections.defaultdict(list)
    for l in open(path):
        m=re.match(r"Benchmark(LR189\w+/\S+?)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+(.*)",l)
        if m:
            mem=re.search(r"([\d.]+) B/op\s+([\d.]+) allocs/op",m[3])
            stored=re.search(r"([\d.]+) stored_B",m[3])
            rows[m[1]].append((float(m[2]),float(mem[1]),float(mem[2]),float(stored[1]) if stored else 0))
    for key,samples in sorted(rows.items()):
        assert len(samples)==5
        print(path.rsplit("/",1)[-1],key,len(samples),*(statistics.median(c) for c in zip(*samples)),sep="\t")
